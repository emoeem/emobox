package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/emoeem/emobox/backend/internal/jsonx"
)

// ---- GET/POST /api/panel-settings -------------------------------------------------
//
// One endpoint for the "backend settings" tab: the mixed inbound port, the eBPF
// inbound capture parameters and the block-QUIC route rule. Everything is
// applied through the regular safe pipeline (check -> backup -> atomic swap ->
// reload/restart), so a bad value can never strand the core.

func findInbound(cfg *jsonx.OrderMap, inboundType string) *jsonx.OrderMap {
	value, ok := cfg.Get("inbounds")
	if !ok {
		return nil
	}
	arr, ok := value.([]jsonx.Value)
	if !ok {
		return nil
	}
	for _, item := range arr {
		if obj, ok := item.(*jsonx.OrderMap); ok {
			if typ, _ := obj.Get("type"); fmt.Sprintf("%v", typ) == inboundType {
				return obj
			}
		}
	}
	return nil
}

func inboundLocalBlock(inbound *jsonx.OrderMap) *jsonx.OrderMap {
	value, ok := inbound.Get("local")
	if !ok {
		return nil
	}
	local, ok := value.(*jsonx.OrderMap)
	if !ok {
		return nil
	}
	return local
}

func numberToInt64(v jsonx.Value) (int64, bool) {
	switch n := v.(type) {
	case json.Number:
		parsed, err := strconv.ParseInt(n.String(), 10, 64)
		return parsed, err == nil
	case float64:
		return int64(n), true
	case int64:
		return n, true
	case int:
		return int64(n), true
	}
	return 0, false
}

func isBlockQuicRule(rule *jsonx.OrderMap) bool {
	if typ, _ := rule.Get("action"); fmt.Sprintf("%v", typ) != "reject" {
		return false
	}
	network, _ := rule.Get("network")
	if fmt.Sprintf("%v", network) != "udp" {
		return false
	}
	// The rule must be exactly "udp 443 reject": no domain/IP scoping keys,
	// otherwise it is user policy, not our switch.
	scoped := false
	for _, key := range []string{"domain", "domain_suffix", "domain_keyword", "domain_regex", "ip_cidr", "rule_set", "port_range", "protocol", "inbound", "clash_mode"} {
		if _, ok := rule.Get(key); ok {
			scoped = true
		}
	}
	if scoped {
		return false
	}
	port, ok := rule.Get("port")
	if !ok {
		return false
	}
	switch p := port.(type) {
	case json.Number, float64, int64, int:
		n, _ := numberToInt64(p)
		return n == 443
	case []jsonx.Value:
		if len(p) == 1 {
			n, _ := numberToInt64(p[0])
			return n == 443
		}
	}
	return false
}

func (h *Handler) handlePanelSettingsGet(w http.ResponseWriter, r *http.Request) {
	cfg, err := h.Deps.S.LoadSingBoxConfig()
	if err != nil {
		writeJSON(w, r, 200, errMap(err.Error()))
		return
	}
	out := okEnvelope()
	out.Set("mixed_present", false)
	out.Set("mixed_port", int64(0))
	out.Set("ebpf_present", false)
	ebpfState := jsonx.NewOrderMap()
	ebpfState.Set("dns_mode", "")
	ebpfState.Set("data_plane", "")
	ebpfState.Set("ipv6", true)
	ebpfState.Set("bypass_private_address", true)
	if mixed := findInbound(cfg, "mixed"); mixed != nil {
		out.Set("mixed_present", true)
		if port, ok := mixed.Get("listen_port"); ok {
			if n, valid := numberToInt64(port); valid {
				out.Set("mixed_port", n)
			}
		}
	}
	if ebpf := findInbound(cfg, "ebpf"); ebpf != nil {
		out.Set("ebpf_present", true)
		if local := inboundLocalBlock(ebpf); local != nil {
			if v, ok := local.Get("dns_mode"); ok {
				ebpfState.Set("dns_mode", fmt.Sprintf("%v", v))
			}
			if v, ok := local.Get("data_plane"); ok {
				ebpfState.Set("data_plane", fmt.Sprintf("%v", v))
			}
			if v, ok := local.Get("ipv6"); ok {
				ebpfState.Set("ipv6", truthyAny(v))
			}
			if v, ok := local.Get("bypass_private_address"); ok {
				ebpfState.Set("bypass_private_address", truthyAny(v))
			}
		}
	}
	out.Set("ebpf", ebpfState)
	out.Set("block_quic", false)
	if route, ok := cfg.Get("route"); ok {
		if routeMap, ok := route.(*jsonx.OrderMap); ok {
			if rules, ok := routeMap.Get("rules"); ok {
				if arr, ok := rules.([]jsonx.Value); ok {
					for _, item := range arr {
						if rule, ok := item.(*jsonx.OrderMap); ok && isBlockQuicRule(rule) {
							out.Set("block_quic", true)
							break
						}
					}
				}
			}
		}
	}
	writeJSON(w, r, 200, out)
}

func (h *Handler) handlePanelSettingsPost(w http.ResponseWriter, r *http.Request) {
	body := h.body(r)
	cfg, err := h.Deps.S.LoadSingBoxConfig()
	if err != nil {
		writeJSON(w, r, 200, errMap(err.Error()))
		return
	}
	changed := []string{}
	if raw, ok := body.Get("mixed_port"); ok {
		port, valid := numberToInt64(raw)
		if !valid || port <= 0 || port > 65535 {
			writeJSON(w, r, 200, errMap("mixed_port 必须是 1-65535"))
			return
		}
		mixed := findInbound(cfg, "mixed")
		if mixed == nil {
			writeJSON(w, r, 200, errMap("配置里没有 mixed 入站"))
			return
		}
		mixed.Set("listen_port", float64(port))
		changed = append(changed, fmt.Sprintf("mixed 端口 → %d", port))
	}
	if raw, ok := body.Get("ebpf"); ok {
		ebpfCfg, ok := raw.(*jsonx.OrderMap)
		if !ok {
			writeJSON(w, r, 200, errMap("ebpf 字段格式错误"))
			return
		}
		ebpf := findInbound(cfg, "ebpf")
		if ebpf == nil {
			writeJSON(w, r, 200, errMap("配置里没有 eBPF 入站"))
			return
		}
		local := inboundLocalBlock(ebpf)
		if local == nil {
			local = jsonx.NewOrderMap()
			local.Set("enabled", true)
			ebpf.Set("local", local)
		}
		for _, key := range []string{"dns_mode", "data_plane"} {
			if v, ok := ebpfCfg.Get(key); ok {
				local.Set(key, fmt.Sprintf("%v", v))
				changed = append(changed, fmt.Sprintf("%s → %v", key, v))
			}
		}
		for _, key := range []string{"ipv6", "bypass_private_address"} {
			if v, ok := ebpfCfg.Get(key); ok {
				local.Set(key, truthyAny(v))
				changed = append(changed, fmt.Sprintf("%s → %v", key, truthyAny(v)))
			}
		}
	}
	if raw, ok := body.Get("block_quic"); ok {
		want := truthyAny(raw)
		route, _ := cfg.Get("route")
		routeMap, _ := route.(*jsonx.OrderMap)
		if routeMap == nil {
			writeJSON(w, r, 200, errMap("配置里没有 route 段"))
			return
		}
		rules, _ := routeMap.Get("rules")
		arr, _ := rules.([]jsonx.Value)
		kept := make([]jsonx.Value, 0, len(arr)+1)
		had := false
		for _, item := range arr {
			if rule, ok := item.(*jsonx.OrderMap); ok && isBlockQuicRule(rule) {
				had = true
				continue
			}
			kept = append(kept, item)
		}
		if want && !had {
			block := jsonx.NewOrderMap()
			block.Set("network", "udp")
			block.Set("port", float64(443))
			block.Set("action", "reject")
			kept = append([]jsonx.Value{block}, kept...)
			changed = append(changed, "屏蔽 QUIC → 开")
		} else if !want && had {
			changed = append(changed, "屏蔽 QUIC → 关")
		}
		routeMap.Set("rules", kept)
	}
	if len(changed) == 0 {
		writeJSON(w, r, 200, okMap("没有要改的字段"))
		return
	}
	result := h.Deps.Configs.Apply(cfg, "panel-settings: "+strings.Join(changed, ", "), true)
	if present, _ := result.Get("ok"); !truthyAny(present) {
		writeJSON(w, r, 200, result)
		return
	}
	result.Set("changed", stringsToAny(changed))
	writeJSON(w, r, 200, result)
}

// ---- POST /api/route-test ---------------------------------------------------------
//
// Two columns in one payload: the rule-chain simulation over the loaded config
// (plain domain/port/network conditions; rule_set entries are reported as
// runtime-data candidates, never guessed) and the real request through the
// mixed inbound with the connection's clash chains attached.

type routeTestStep struct {
	title  string
	badge  string
	detail string
	extra  map[string]string
}

func valueStrings(v jsonx.Value) []string {
	switch t := v.(type) {
	case string:
		return []string{t}
	case []jsonx.Value:
		out := make([]string, 0, len(t))
		for _, item := range t {
			out = append(out, fmt.Sprintf("%v", item))
		}
		return out
	case []string:
		return t
	}
	return nil
}

func domainMatches(host string, rule *jsonx.OrderMap) (bool, string) {
	if values := valueStrings(mustGet(rule, "domain")); values != nil {
		for _, d := range values {
			if d == host {
				return true, fmt.Sprintf("domain 完整匹配 %s", d)
			}
		}
	}
	if values := valueStrings(mustGet(rule, "domain_suffix")); values != nil {
		for _, suffix := range values {
			if host == strings.TrimPrefix(suffix, ".") || strings.HasSuffix(host, "."+strings.TrimPrefix(suffix, ".")) {
				return true, fmt.Sprintf("domain_suffix 命中 %s", suffix)
			}
		}
	}
	if values := valueStrings(mustGet(rule, "domain_keyword")); values != nil {
		for _, keyword := range values {
			if strings.Contains(host, keyword) {
				return true, fmt.Sprintf("domain_keyword 命中 %s", keyword)
			}
		}
	}
	if values := valueStrings(mustGet(rule, "domain_regex")); values != nil {
		for _, pattern := range values {
			if re, err := regexp.Compile(pattern); err == nil && re.MatchString(host) {
				return true, fmt.Sprintf("domain_regex 命中 %s", pattern)
			}
		}
	}
	return false, ""
}

func mustGet(obj *jsonx.OrderMap, key string) jsonx.Value {
	v, _ := obj.Get(key)
	return v
}

func ruleHasCondition(rule *jsonx.OrderMap, keys ...string) bool {
	for _, key := range keys {
		if _, ok := rule.Get(key); ok {
			return true
		}
	}
	return false
}

func (h *Handler) handleRouteTest(w http.ResponseWriter, r *http.Request) {
	body := h.body(r)
	host := strings.TrimSpace(strings.ToLower(bodyString(body, "host", "")))
	host = strings.TrimSuffix(strings.TrimPrefix(host, "https://"), "http://")
	if cut := strings.Index(host, "/"); cut > 0 {
		host = host[:cut]
	}
	if host == "" {
		writeJSON(w, r, 200, errMap("host 不能为空"))
		return
	}
	cfg, err := h.Deps.S.LoadSingBoxConfig()
	if err != nil {
		writeJSON(w, r, 200, errMap(err.Error()))
		return
	}

	steps := make([]jsonx.Value, 0, 6)
	addStep := func(step routeTestStep) {
		obj := jsonx.NewOrderMap()
		obj.Set("title", step.title)
		obj.Set("badge", step.badge)
		obj.Set("detail", step.detail)
		for key, value := range step.extra {
			obj.Set(key, value)
		}
		steps = append(steps, obj)
	}

	addStep(routeTestStep{title: "发起访问", badge: "域名", detail: host})

	// DNS resolution: first matching dns.rules server, else dns.final.
	dnsServer := ""
	dnsDetail := "未配置 DNS"
	if dnsValue, ok := cfg.Get("dns"); ok {
		if dns, ok := dnsValue.(*jsonx.OrderMap); ok {
			dnsServer = fmt.Sprintf("%v", mustGet(dns, "final"))
			if rules, ok := dns.Get("rules"); ok {
				if arr, ok := rules.([]jsonx.Value); ok {
					for index, item := range arr {
						rule, ok := item.(*jsonx.OrderMap)
						if !ok {
							continue
						}
						// A reject/predefined action answers the query itself and
						// has no server field; keep walking instead of reporting
						// a nil resolver.
						action := fmt.Sprintf("%v", mustGet(rule, "action"))
						hasServer := false
						if _, ok := rule.Get("server"); ok {
							hasServer = true
						}
						if action != "" && action != "route" && action != "<nil>" && !hasServer {
							continue
						}
						if matched, why := domainMatches(host, rule); matched {
							dnsServer = fmt.Sprintf("%v", mustGet(rule, "server"))
							dnsDetail = fmt.Sprintf("dns.rules 第 %d 条：%s", index+1, why)
							break
						}
						if ruleSet := valueStrings(mustGet(rule, "rule_set")); len(ruleSet) > 0 && !ruleHasCondition(rule, "domain", "domain_suffix", "domain_keyword", "domain_regex") {
							dnsServer = fmt.Sprintf("%v", mustGet(rule, "server"))
							dnsDetail = fmt.Sprintf("dns.rules 第 %d 条：rule_set %s（运行时数据）", index+1, strings.Join(ruleSet, ", "))
							break
						}
					}
				}
			}
			if server := findDNSServer(dns, dnsServer); server != nil {
				dnsDetail += fmt.Sprintf("；服务器 %v(%v)", mustGet(server, "server"), mustGet(server, "type"))
				if detour := mustGet(server, "detour"); detour != nil && detour != "" {
					dnsDetail += fmt.Sprintf("，detour %v", detour)
				}
			}
		}
	}
	addStep(routeTestStep{title: "DNS 解析", badge: "规则推算", detail: dnsDetail, extra: map[string]string{"server": dnsServer}})

	// Capture entry: eBPF inbound + per-app policy summary.
	if ebpf := findInbound(cfg, "ebpf"); ebpf != nil {
		policy := "off"
		if h.Deps.Ebpf != nil {
			if state := h.Deps.Ebpf.PolicyOf(cfg); state != nil {
				if mode, ok := state.Get("mode"); ok {
					policy = fmt.Sprintf("%v", mode)
				}
			}
		}
		addStep(routeTestStep{title: "业务入口", badge: "eBPF 入站", detail: fmt.Sprintf("cgroup 捕获进内核；分应用策略 %s", policy)})
	} else {
		addStep(routeTestStep{title: "业务入口", badge: "配置推算", detail: "配置里没有 eBPF 入站，流量经端口型入站进入内核"})
	}

	// Rule matching: plain conditions decide; rule_set hits are candidates.
	matched := ""
	matchedWhy := ""
	reject := false
	if route, ok := cfg.Get("route"); ok {
		if routeMap, ok := route.(*jsonx.OrderMap); ok {
			if rules, ok := routeMap.Get("rules"); ok {
				if arr, ok := rules.([]jsonx.Value); ok {
					for index, item := range arr {
						rule, _ := item.(*jsonx.OrderMap)
						if rule == nil {
							continue
						}
						hit, why := domainMatches(host, rule)
						if ruleSet := valueStrings(mustGet(rule, "rule_set")); len(ruleSet) > 0 && !ruleHasCondition(rule, "domain", "domain_suffix", "domain_keyword", "domain_regex") {
							matched, matchedWhy = fmt.Sprintf("%v", mustGet(rule, "outbound")), fmt.Sprintf("第 %d 条 rule_set %s（运行时数据，可能命中）", index+1, strings.Join(ruleSet, ", "))
							if action, _ := rule.Get("action"); fmt.Sprintf("%v", action) == "reject" {
								reject = true
								matched = "reject"
							}
							break
						}
						if hit {
							matchedWhy = fmt.Sprintf("第 %d 条：%s", index+1, why)
							if action, _ := rule.Get("action"); fmt.Sprintf("%v", action) == "reject" {
								reject = true
								matched = "reject"
							} else {
								matched = fmt.Sprintf("%v", mustGet(rule, "outbound"))
							}
							break
						}
					}
				}
			}
			if !reject && matched == "" {
				final, _ := routeMap.Get("final")
				matched = fmt.Sprintf("%v", final)
				matchedWhy = "没有规则命中，走 final"
			}
		}
	}
	step := routeTestStep{title: "规则匹配", badge: "规则推算", detail: matchedWhy, extra: map[string]string{"outbound": matched}}
	if reject {
		step.badge = "拒绝"
		addStep(step)
		writeJSON(w, r, 200, routeTestResult(steps, "reject", nil, nil))
		return
	}
	addStep(step)
	addStep(routeTestStep{title: "最终出口", badge: "代理/直连", detail: matched, extra: map[string]string{"outbound": matched}})

	chain := h.resolveChain(matched, cfg)

	// Real request through the mixed inbound, then find the connection in the
	// clash API to report the kernel's actual decision.
	real := jsonx.NewOrderMap()
	proxyURL := ""
	if mixed := findInbound(cfg, "mixed"); mixed != nil {
		if port, ok := mixed.Get("listen_port"); ok {
			if n, valid := numberToInt64(port); valid && n > 0 {
				proxyURL = fmt.Sprintf("http://127.0.0.1:%d", n)
			}
		}
	}
	if proxyURL == "" {
		real.Set("ok", false)
		real.Set("message", "配置里没有 mixed 入站，无法实测")
	} else {
		proxy, proxyErr := url.Parse(proxyURL)
		if proxyErr != nil {
			real.Set("ok", false)
			real.Set("message", proxyErr.Error())
		} else {
			client := &http.Client{
				Timeout:   12 * time.Second,
				Transport: &http.Transport{Proxy: http.ProxyURL(proxy)},
			}
			started := time.Now()
			resp, requestErr := client.Get("https://" + host + "/")
			real.Set("duration_ms", time.Since(started).Milliseconds())
			if requestErr != nil {
				real.Set("ok", false)
				real.Set("message", requestErr.Error())
			} else {
				resp.Body.Close()
				real.Set("ok", true)
				real.Set("status", resp.StatusCode)
			}
		}
		if connection := h.findTestConnection(host); connection != nil {
			real.Set("chains", valueStrings(mustGet(connection, "chains")))
			real.Set("rule", fmt.Sprintf("%v", mustGet(connection, "rule")))
			real.Set("rule_payload", fmt.Sprintf("%v", mustGet(connection, "rulePayload")))
		}
	}

	writeJSON(w, r, 200, routeTestResult(steps, matched, stringsToAny(chain), real))
}

func routeTestResult(steps []jsonx.Value, outbound string, chain []jsonx.Value, real *jsonx.OrderMap) *jsonx.OrderMap {
	out := okEnvelope()
	out.Set("steps", steps)
	out.Set("outbound", outbound)
	if chain != nil {
		out.Set("chain", chain)
	}
	if real != nil {
		out.Set("real", real)
	}
	return out
}

func findDNSServer(dns *jsonx.OrderMap, tag string) *jsonx.OrderMap {
	servers, ok := dns.Get("servers")
	if !ok {
		return nil
	}
	arr, ok := servers.([]jsonx.Value)
	if !ok {
		return nil
	}
	for _, item := range arr {
		if server, ok := item.(*jsonx.OrderMap); ok {
			if serverTag, _ := server.Get("tag"); fmt.Sprintf("%v", serverTag) == tag {
				return server
			}
		}
	}
	return nil
}

// resolveChain expands selector/urltest groups into the concrete node chain
// using the clash API's live proxy map; missing data degrades to [tag].
func (h *Handler) resolveChain(tag string, cfg *jsonx.OrderMap) []string {
	chain := []string{tag}
	proxies := h.Deps.Clash.Proxies()
	if proxies == nil {
		return chain
	}
	// Proxies() returns {groups: [{name, type, now, ...}], nodes: [...]}, not
	// the raw clash map; build name -> (type, now) from the group list.
	type groupInfo struct{ typ, now string }
	groups := map[string]groupInfo{}
	if groupValues, ok := mustGet(proxies, "groups").([]jsonx.Value); ok {
		for _, item := range groupValues {
			entry, ok := item.(*jsonx.OrderMap)
			if !ok {
				continue
			}
			name := fmt.Sprintf("%v", mustGet(entry, "name"))
			groups[name] = groupInfo{
				typ: strings.ToLower(fmt.Sprintf("%v", mustGet(entry, "type"))),
				now: fmt.Sprintf("%v", mustGet(entry, "now")),
			}
		}
	}
	current := tag
	seen := map[string]bool{current: true}
	for depth := 0; depth < 8; depth++ {
		info, ok := groups[current]
		if !ok || (info.typ != "selector" && info.typ != "urltest") {
			break
		}
		if info.now == "" || info.now == "<nil>" || seen[info.now] {
			break
		}
		seen[info.now] = true
		chain = append(chain, info.now)
		current = info.now
	}
	return chain
}

// ---- GET /api/subscriptions/{id}/nodes --------------------------------------------

func (h *Handler) handleSubNodes(w http.ResponseWriter, r *http.Request) {
	list, found := h.Deps.Subs.SubNodes(r.PathValue("id"))
	if !found {
		writeJSON(w, r, 404, errMap("找不到订阅"))
		return
	}
	if list == nil {
		list = []jsonx.Value{}
	}
	out := okEnvelope()
	out.Set("nodes", list)
	writeJSON(w, r, 200, out)
}

// httpProbe kept as a seam for future method/body options.

func (h *Handler) findTestConnection(host string) *jsonx.OrderMap {
	connections := h.Deps.Clash.Connections()
	if connections == nil {
		return nil
	}
	arr, ok := mustGet(connections, "connections").([]jsonx.Value)
	if !ok {
		return nil
	}
	var found *jsonx.OrderMap
	for _, item := range arr {
		conn, ok := item.(*jsonx.OrderMap)
		if !ok {
			continue
		}
		if metadata, ok := mustGet(conn, "metadata").(*jsonx.OrderMap); ok {
			connHost := fmt.Sprintf("%v", mustGet(metadata, "host"))
			if strings.EqualFold(connHost, host) {
				found = conn
			}
		}
	}
	return found
}
