// Subscription fetching, mirroring the Python fetch(): http/https only,
// optional fixed proxy, 45s timeout, Subscription-Userinfo parsing.
package subs

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/emoeem/emobox/backend/internal/settings"
)

// maxSubscriptionBytes caps how much of a subscription response we read. A
// hostile or broken server can otherwise stream unbounded data into a process
// that runs as root.
const maxSubscriptionBytes = 8 << 20 // 8 MiB

// ParseUserinfo ports parse_userinfo: only upload/download/total/expire ints.
func ParseUserinfo(header string) map[string]int64 {
	info := map[string]int64{}
	for _, part := range strings.Split(header, ";") {
		key, value, found := strings.Cut(strings.TrimSpace(part), "=")
		key = strings.ToLower(key)
		if !found {
			continue
		}
		switch key {
		case "upload", "download", "total", "expire":
		default:
			continue
		}
		number, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
		if err != nil {
			continue
		}
		info[key] = number
	}
	return info
}

// blockedTarget reports whether host resolves to an address the panel must not
// fetch from. Loopback and link-local (169.254.0.0/16, fe80::/10) are refused
// so a subscription URL cannot be used to probe the host itself or the cloud
// metadata endpoint. RFC1918 space is still allowed: self-hosting a
// subscription on the LAN is a normal setup for this tool.
func validateSubscriptionRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= 10 {
		return errors.New("订阅重定向次数过多")
	}
	if req.URL.Scheme != "http" && req.URL.Scheme != "https" {
		return errors.New("订阅重定向只允许 http/https")
	}
	host := req.URL.Hostname()
	if host == "" || blockedTarget(host) {
		return errors.New("订阅重定向指向本机或链路本地地址，已拒绝")
	}
	return nil
}

func blockedIP(ip net.IP) bool {
	addr, ok := netip.AddrFromSlice(ip)
	if !ok {
		return true
	}
	addr = addr.Unmap()
	return blockedAddr(addr) || addr.IsLoopback()
}

// An explicitly configured local proxy is a trusted hop, so loopback is
// allowed for the proxy itself. Link-local, unspecified and multicast remain
// blocked. The proxy may resolve the ultimate destination remotely.
func blockedProxyIP(ip net.IP) bool {
	addr, ok := netip.AddrFromSlice(ip)
	if !ok {
		return true
	}
	return blockedAddr(addr.Unmap())
}

var cgnatPrefix = netip.MustParsePrefix("100.64.0.0/10")

func blockedAddr(addr netip.Addr) bool {
	if !addr.IsValid() || addr.IsUnspecified() || addr.IsLinkLocalUnicast() || addr.IsLinkLocalMulticast() || addr.IsMulticast() {
		return true
	}
	// Alibaba Cloud metadata uses 100.100.100.200 in the CGNAT range.
	if cgnatPrefix.Contains(addr) {
		return true
	}
	return false
}

func blockedTarget(host string) bool {
	return blockedHost(host, blockedIP)
}

func blockedProxyTarget(host string) bool {
	return blockedHost(host, blockedProxyIP)
}

func blockedHost(host string, isBlocked func(net.IP) bool) bool {
	ips, err := net.LookupIP(host)
	if err != nil || len(ips) == 0 {
		return true
	}
	for _, ip := range ips {
		if isBlocked(ip) {
			return true
		}
	}
	return false
}

// pinnedDialContext resolves the destination once, validates every returned
// address, then connects to one of those exact IPs. This closes the gap where
// validation and the transport performed separate DNS lookups.
func pinnedDialContext(ctx context.Context, network, address string) (net.Conn, error) {
	return pinnedDialContextPolicy(ctx, network, address, false)
}

func pinnedProxyDialContext(ctx context.Context, network, address string) (net.Conn, error) {
	return pinnedDialContextPolicy(ctx, network, address, true)
}

func pinnedDialContextPolicy(ctx context.Context, network, address string, allowLoopback bool) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, err
	}
	ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, fmt.Errorf("订阅主机 DNS 解析失败: %w", err)
	}
	if len(ips) == 0 {
		return nil, errors.New("订阅主机没有可用 DNS 地址")
	}
	for _, item := range ips {
		blocked := blockedIP(item.IP)
		if allowLoopback {
			blocked = blockedProxyIP(item.IP)
		}
		if blocked {
			return nil, errors.New("订阅主机解析到禁止访问的地址，已拒绝")
		}
	}
	dialer := &net.Dialer{Timeout: 15 * time.Second, KeepAlive: 30 * time.Second}
	var lastErr error
	for _, item := range ips {
		conn, dialErr := dialer.DialContext(ctx, network, net.JoinHostPort(item.IP.String(), port))
		if dialErr == nil {
			return conn, nil
		}
		lastErr = dialErr
	}
	return nil, lastErr
}

// httpFetch is the real Fetcher.
func (st *Subscriptions) httpFetch(target string) (bool, string, map[string]int64) {
	parsed, err := url.Parse(target)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return false, "订阅 URL 只支持 http/https", map[string]int64{}
	}
	host := parsed.Hostname()
	if host == "" {
		return false, "订阅 URL 缺少主机名", map[string]int64{}
	}
	if blockedTarget(host) {
		return false, "订阅 URL 指向本机或链路本地地址，已拒绝", map[string]int64{}
	}
	transport := &http.Transport{DialContext: pinnedDialContext}
	if proxy := st.S.String("subscription_proxy"); proxy != "" {
		proxyURL, parseErr := url.Parse(proxy)
		if parseErr != nil || proxyURL.Hostname() == "" || (proxyURL.Scheme != "http" && proxyURL.Scheme != "https" && proxyURL.Scheme != "socks5") {
			return false, "订阅代理 URL 无效，仅支持 http/https/socks5", map[string]int64{}
		}
		if blockedProxyTarget(proxyURL.Hostname()) {
			return false, "订阅代理指向链路本地或多播地址，已拒绝", map[string]int64{}
		}
		transport.DialContext = pinnedProxyDialContext
		transport.Proxy = http.ProxyURL(proxyURL)
	}
	defer transport.CloseIdleConnections()
	client := &http.Client{
		Timeout:       45 * time.Second,
		Transport:     transport,
		CheckRedirect: validateSubscriptionRedirect,
	}
	req, err := http.NewRequest(http.MethodGet, target, nil)
	if err != nil {
		return false, err.Error(), map[string]int64{}
	}
	req.Header.Set("User-Agent", "sing-box-panel/"+settings.Version)
	resp, err := client.Do(req)
	if err != nil {
		return false, err.Error(), map[string]int64{}
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxSubscriptionBytes+1))
	if err != nil {
		return false, err.Error(), map[string]int64{}
	}
	if len(raw) > maxSubscriptionBytes {
		return false, "订阅内容超过 8 MiB，已中止", map[string]int64{}
	}
	text := strings.ToValidUTF8(string(raw), "\uFFFD")
	userinfo := ParseUserinfo(resp.Header.Get("Subscription-Userinfo"))
	return true, text, userinfo
}
