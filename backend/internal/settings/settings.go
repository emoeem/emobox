// Package settings ports the Python Settings class: panel.json loading,
// defaults, token lifecycle, sing-box config access and the egress-IP cache.
package settings

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/emoeem/emobox/backend/internal/jsonx"
	"github.com/emoeem/emobox/backend/internal/sysutil"
)

func logf(format string, args ...any) {
	sysutil.Logf(format, args...)
}

// Version is overridden at build time via -ldflags.
var Version = "1.0.0"

// Defaults mirror DEFAULT_CONFIG in the Python backend.
const (
	DefaultListen        = "127.0.0.1"
	DefaultPort          = 9096
	DefaultSingBoxConfig = "/etc/sing-box/config.json"
	DefaultService       = "sing-box"
	DefaultSingBoxBin    = "/usr/bin/sing-box"
	DefaultClashAPI      = "http://127.0.0.1:9090"
	DefaultStateDir      = "/var/lib/emobox"
	// DefaultUIDir is empty on purpose: the UI dist is go:embed'ed into the
	// binary and served from memory. A panel.json ui_dir pointing at a real
	// directory overrides the embedded copy (dev workflow).
	DefaultUIDir                      = ""
	DefaultSubscriptionProxy          = "http://127.0.0.1:7892"
	DefaultManagedGroup               = "Proxy"
	DefaultManagedURLTest             = "Auto"
	DefaultRestartTimeout             = 20
	DefaultBackupKeep                 = 30
	DefaultSubscriptionUpdateInterval = 0
	DefaultSchedulerTick              = 30
	DefaultGeoIPDatabase              = "/usr/share/GeoIP/GeoLite2-City.mmdb"
)

// Settings holds the effective panel configuration.
type Settings struct {
	Data map[string]any

	DryRun bool

	tokenCreated bool
	tokenMu      sync.Mutex

	secretMu    sync.Mutex
	secretMTime int64
	secretVal   string

	egressMu    sync.Mutex
	egressAt    time.Time
	egressValue string
	egressHave  bool

	// managedMu serializes read-modify-write cycles on managed.json.
	managedMu sync.Mutex
}

// Load builds Settings from the optional config path.
func Load(path string, dryRun bool) (*Settings, error) {
	s := &Settings{DryRun: dryRun}
	s.Data = map[string]any{
		"listen":                       DefaultListen,
		"port":                         float64(DefaultPort),
		"sing_box_config":              DefaultSingBoxConfig,
		"service":                      DefaultService,
		"sing_box_bin":                 DefaultSingBoxBin,
		"clash_api":                    DefaultClashAPI,
		"state_dir":                    DefaultStateDir,
		"ui_dir":                       DefaultUIDir,
		"default_theme":                "",
		"subscription_proxy":           DefaultSubscriptionProxy,
		"managed_group":                DefaultManagedGroup,
		"managed_urltest":              DefaultManagedURLTest,
		"restart_timeout":              float64(DefaultRestartTimeout),
		"apply_strategy":               "reload-first",
		"health_probe_url":             "",
		"backup_keep":                  float64(DefaultBackupKeep),
		"subscription_update_interval": float64(DefaultSubscriptionUpdateInterval),
		"subscription_scheduler_tick":  float64(DefaultSchedulerTick),
		"geoip_database":               DefaultGeoIPDatabase,
		"egress_ip":                    "",
		"egress_ip_probe_url":          "",
	}
	// emobox 默认读取 /etc/emobox/panel.json（emobox.install 负责把旧路径迁过来）。
	if path == "" {
		path = "/etc/emobox/panel.json"
	}
	// 显式传入的配置文件不存在时必须 fail fast：静默回落默认值会让面板拿着
	// /var/lib/emobox 下的随机令牌启动，看起来"正常运行"却拒绝一切已知令牌。
	if path != "/etc/emobox/panel.json" {
		if _, err := os.Stat(path); err != nil {
			return nil, fmt.Errorf("配置文件不存在: %s", path)
		}
	}
	explicitStateDir := false
	if path != "" {
		// Python 版行为：读不到或解析失败 → 记日志并使用默认值，绝不因此退出。
		raw, err := os.ReadFile(path)
		if err != nil {
			if !os.IsNotExist(err) {
				logf("读取面板配置 %s 失败：%v，使用默认值", path, err)
			}
		} else {
			fileData, err := jsonx.ParseObject(string(raw))
			if err != nil {
				logf("读取面板配置 %s 失败：%v，使用默认值", path, err)
			} else {
				for _, key := range fileData.Keys() {
					value, _ := fileData.Get(key)
					s.Data[key] = value
					if key == "state_dir" {
						explicitStateDir = true
					}
				}
			}
		}
	}
	// dry-run 只在配置没有显式指定 state_dir 时才改用临时目录。
	if dryRun && !explicitStateDir {
		if env := os.Getenv("PANEL_STATE_DIR"); env != "" {
			s.Data["state_dir"] = env
		} else {
			s.Data["state_dir"] = "/tmp/sing-box-panel-state"
		}
	}
	return s, nil
}

// Get returns a raw setting.
func (s *Settings) Get(key string) any { return s.Data[key] }

// GetDefault returns the setting or the fallback.
func (s *Settings) GetDefault(key string, fallback any) any {
	if value, ok := s.Data[key]; ok && value != nil {
		return value
	}
	return fallback
}

// String returns a string setting.
func (s *Settings) String(key string) string {
	value, _ := s.Data[key].(string)
	return value
}

// Int returns an int setting (numbers arrive as float64 from JSON).
func (s *Settings) Int(key string, fallback int) int {
	switch v := s.Data[key].(type) {
	case float64:
		return int(v)
	case int:
		return v
	case int64:
		return int(v)
	case json.Number:
		if parsed, err := strconv.Atoi(v.String()); err == nil {
			return parsed
		}
	}
	return fallback
}

// ListenAddr returns "host:port" honouring --listen/--port overrides.
func (s *Settings) ListenAddr() string {
	port := s.Int("port", DefaultPort)
	return net.JoinHostPort(s.String("listen"), strconv.Itoa(port))
}

// StateDir returns the effective state directory (evaluated lazily so tests
// can override it after Load).
func (s *Settings) StateDir() string { return s.String("state_dir") }

// TokenFile is the token path inside the state dir.
func (s *Settings) TokenFile() string { return filepath.Join(s.StateDir(), "token") }

// TokenCreated reports whether this process generated the token.
func (s *Settings) TokenCreated() bool { return s.tokenCreated }

// Token returns the panel token, creating the file on first use (the Python
// backend re-reads it per request, so token rotation via PANEL_TOKEN or the
// file is honoured without a restart).
func (s *Settings) Token() (string, error) {
	// Serialize first-run creation so concurrent requests cannot each return a
	// different token while racing to overwrite the token file.
	s.tokenMu.Lock()
	defer s.tokenMu.Unlock()
	if env := os.Getenv("PANEL_TOKEN"); env != "" {
		return env, nil
	}
	if err := os.MkdirAll(s.StateDir(), 0o700); err != nil {
		return "", err
	}
	if err := os.Chmod(s.StateDir(), 0o700); err != nil {
		return "", fmt.Errorf("修正状态目录权限失败: %w", err)
	}
	tokenFile := s.TokenFile()
	if info, statErr := os.Lstat(tokenFile); statErr == nil {
		if !info.Mode().IsRegular() {
			return "", fmt.Errorf("访问令牌路径不是普通文件，拒绝读取: %s", tokenFile)
		}
		raw, readErr := os.ReadFile(tokenFile)
		if readErr != nil {
			return "", readErr
		}
		if value := strings.TrimSpace(string(raw)); value != "" {
			if err := os.Chmod(tokenFile, 0o600); err != nil {
				return "", fmt.Errorf("修正访问令牌文件权限失败: %w", err)
			}
			return value, nil
		}
		if err := os.Remove(tokenFile); err != nil {
			return "", fmt.Errorf("移除空访问令牌文件失败: %w", err)
		}
	} else if !os.IsNotExist(statErr) {
		return "", statErr
	}
	value, err := newToken()
	if err != nil {
		return "", err
	}
	file, err := os.OpenFile(tokenFile, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if os.IsExist(err) {
		// Another process may have initialized the token concurrently.
		info, statErr := os.Lstat(tokenFile)
		if statErr != nil || !info.Mode().IsRegular() {
			return "", fmt.Errorf("并发创建的访问令牌文件不安全: %s", tokenFile)
		}
		raw, readErr := os.ReadFile(tokenFile)
		if readErr != nil {
			return "", readErr
		}
		if strings.TrimSpace(string(raw)) == "" {
			return "", fmt.Errorf("并发创建的访问令牌文件为空: %s", tokenFile)
		}
		if chmodErr := os.Chmod(tokenFile, 0o600); chmodErr != nil {
			return "", fmt.Errorf("修正访问令牌文件权限失败: %w", chmodErr)
		}
		return strings.TrimSpace(string(raw)), nil
	}
	if err != nil {
		return "", err
	}
	if _, err := file.WriteString(value + "\n"); err != nil {
		_ = file.Close()
		_ = os.Remove(tokenFile)
		return "", err
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		_ = os.Remove(tokenFile)
		return "", err
	}
	if err := file.Close(); err != nil {
		_ = os.Remove(tokenFile)
		return "", err
	}
	s.tokenCreated = true
	return value, nil
}

func newToken() (string, error) {
	raw := make([]byte, 24)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

// SingBoxConfigPath returns the managed sing-box config path.
func (s *Settings) SingBoxConfigPath() string { return s.String("sing_box_config") }

// LoadSingBoxConfig reads the live sing-box config (comment tolerant).
func (s *Settings) LoadSingBoxConfig() (*jsonx.OrderMap, error) {
	raw, err := os.ReadFile(s.SingBoxConfigPath())
	if err != nil {
		return nil, err
	}
	return jsonx.ParseObject(string(raw))
}

// DumpSingBoxConfig serializes the config the way the Python backend does.
func (s *Settings) DumpSingBoxConfig(cfg *jsonx.OrderMap) string {
	return jsonx.Dump(cfg)
}

// ClashSecret reads experimental.clash_api.secret, cached by file mtime.
func (s *Settings) ClashSecret() string {
	path := s.SingBoxConfigPath()
	info, err := os.Stat(path)
	if err != nil {
		return ""
	}
	mtime := info.ModTime().UnixNano()
	s.secretMu.Lock()
	defer s.secretMu.Unlock()
	if s.secretMTime == mtime {
		return s.secretVal
	}
	value := ""
	if cfg, err := s.LoadSingBoxConfig(); err == nil {
		if experimental, ok := cfg.Get("experimental"); ok {
			if expMap, ok := experimental.(*jsonx.OrderMap); ok {
				if clash, ok := expMap.Get("clash_api"); ok {
					if clashMap, ok := clash.(*jsonx.OrderMap); ok {
						if secret, ok := clashMap.Get("secret"); ok {
							if str, ok := secret.(string); ok {
								value = str
							}
						}
					}
				}
			}
		}
	}
	s.secretMTime = mtime
	s.secretVal = value
	return value
}

// EgressConfigured reports whether egress_ip or egress_ip_probe_url is set, so
// the panel can distinguish "not configured" from "probe failed" without
// issuing a request.
func (s *Settings) EgressConfigured() bool {
	if configured := strings.TrimSpace(s.String("egress_ip")); configured != "" && net.ParseIP(configured) != nil {
		return true
	}
	return strings.TrimSpace(s.String("egress_ip_probe_url")) != ""
}

// EgressIP returns the configured egress IP or probes egress_ip_probe_url
// (cached: 6h on success, 300s on failure). No request without config.
func (s *Settings) EgressIP() string {
	configured := strings.TrimSpace(s.String("egress_ip"))
	if configured != "" && net.ParseIP(configured) != nil {
		return configured
	}
	probeURL := strings.TrimSpace(s.String("egress_ip_probe_url"))
	if probeURL == "" {
		return ""
	}
	s.egressMu.Lock()
	defer s.egressMu.Unlock()
	ttl := 300 * time.Second
	if s.egressHave {
		ttl = 6 * time.Hour
	}
	if s.egressHave && time.Since(s.egressAt) < ttl {
		return s.egressValue
	}
	value := ""
	client := &http.Client{Timeout: 5 * time.Second}
	req, err := http.NewRequest(http.MethodGet, probeURL, nil)
	if err == nil {
		req.Header.Set("User-Agent", "sing-box-panel/"+Version)
		if resp, err := client.Do(req); err == nil {
			defer resp.Body.Close()
			buf := make([]byte, 128)
			n, _ := resp.Body.Read(buf)
			candidate := strings.TrimSpace(string(buf[:n]))
			if net.ParseIP(candidate) != nil {
				value = candidate
			}
		}
	}
	s.egressAt = time.Now()
	s.egressValue = value
	s.egressHave = true
	return value
}

// SubsFile is the subscriptions store path.
func (s *Settings) SubsFile() string { return filepath.Join(s.StateDir(), "subscriptions.json") }

// ManagedFile is the managed-tags store path.
func (s *Settings) ManagedFile() string { return filepath.Join(s.StateDir(), "managed.json") }

// ReadJSON reads a JSON file, returning the default on any error.
func (s *Settings) ReadJSON(path string, fallback jsonx.Value) jsonx.Value {
	raw, err := os.ReadFile(path)
	if err != nil {
		return fallback
	}
	value, err := jsonx.Parse(string(raw))
	if err != nil {
		return fallback
	}
	return value
}

// WriteJSON atomically writes a JSON document (0600, like the Python backend).
func (s *Settings) WriteJSON(path string, value jsonx.Value) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(jsonx.Dump(value)), 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		return err
	}
	return os.Chmod(path, 0o600)
}

// Subscriptions loads the raw subscription list.
func (s *Settings) Subscriptions() []*jsonx.OrderMap {
	return orderListOf(s.ReadJSON(s.SubsFile(), jsonx.Value([]jsonx.Value{})))
}

// Managed loads managed.json with the Python defaults.
func (s *Settings) Managed() *jsonx.OrderMap {
	value := s.ReadJSON(s.ManagedFile(), nil)
	if obj, ok := value.(*jsonx.OrderMap); ok {
		return obj
	}
	managed := jsonx.NewOrderMap()
	managed.Set("outbound_tags", []jsonx.Value{})
	managed.Set("group_members", jsonx.NewOrderMap())
	return managed
}

// UpdateManaged applies fn to the current managed.json and writes the result
// while holding a process-wide lock. Every writer (subscription apply, policy
// overrides, node exclude, restore reconciliation) goes through here so a
// read-modify-write can never clobber a concurrent one.
func (s *Settings) UpdateManaged(fn func(current *jsonx.OrderMap) *jsonx.OrderMap) error {
	s.managedMu.Lock()
	defer s.managedMu.Unlock()
	next := fn(s.Managed())
	if next == nil {
		return nil
	}
	return s.WriteJSON(s.ManagedFile(), next)
}

func orderListOf(value jsonx.Value) []*jsonx.OrderMap {
	arr, ok := value.([]jsonx.Value)
	if !ok {
		return nil
	}
	out := make([]*jsonx.OrderMap, 0, len(arr))
	for _, item := range arr {
		if obj, ok := item.(*jsonx.OrderMap); ok {
			out = append(out, obj)
		}
	}
	return out
}
