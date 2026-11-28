// Package singbox ports ConfigManager: backup/check/apply with the
// validate → atomic replace → restart → health check → rollback pipeline.
package singbox

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/emoeem/emobox/backend/internal/jsonx"
	"github.com/emoeem/emobox/backend/internal/settings"
	"github.com/emoeem/emobox/backend/internal/systemd"
	"github.com/emoeem/emobox/backend/internal/sysutil"
)

// Result mirrors the {ok, message, backup?} envelope.
type Result struct {
	OK      bool
	Message string
	Backup  string
}

func okResult(msg, backup string) *jsonx.OrderMap {
	m := jsonx.NewOrderMap()
	m.Set("ok", true)
	m.Set("message", msg)
	if backup != "" {
		m.Set("backup", backup)
	}
	return m
}

func errResult(msg string) *jsonx.OrderMap {
	m := jsonx.NewOrderMap()
	m.Set("ok", false)
	m.Set("message", msg)
	return m
}

// Manager owns the config pipeline. Safe for concurrent use.
type Manager struct {
	S       *settings.Settings
	Service *systemd.Service

	mu sync.Mutex
}

// New builds a Manager.
func New(s *settings.Settings, svc *systemd.Service) *Manager {
	return &Manager{S: s, Service: svc}
}

// BackupDir ensures and returns <config dir>/backups.
func (m *Manager) BackupDir() string {
	dir := filepath.Join(filepath.Dir(m.S.SingBoxConfigPath()), "backups")
	if err := os.MkdirAll(dir, 0o700); err == nil {
		// Config backups contain API secrets and outbound credentials. Enforce
		// the private mode even when the directory already existed.
		_ = os.Chmod(dir, 0o700)
	}
	return dir
}

var reasonSanitizer = regexp.MustCompile(`[^a-zA-Z0-9_-]`)

// backupNameRe pins a backup to the exact shape Backup() produces:
// config.<yyyymmdd-hhmmss>.<reason>.json. Restore and download both take a
// name straight from the request, so anything outside this shape (path
// separators, "..", absolute paths) is rejected instead of being joined onto
// the backup directory.
var backupNameRe = regexp.MustCompile(`^config\.[0-9]{8}-[0-9]{6}\.[A-Za-z0-9_-]{1,64}\.json$`)

// ValidBackupName reports whether name is a backup file name this process
// could have produced.
func ValidBackupName(name string) bool {
	return backupNameRe.MatchString(name)
}

// ResolveBackupPath joins name onto the backup dir and verifies the result
// still lives inside it. Returns "" when name is not a plain backup name or
// escapes the directory.
func (m *Manager) ResolveBackupPath(name string) string {
	if !ValidBackupName(name) {
		return ""
	}
	baseAbs, err := filepath.Abs(m.BackupDir())
	if err != nil {
		return ""
	}
	target := filepath.Clean(filepath.Join(baseAbs, name))
	if !strings.HasPrefix(target, baseAbs+string(filepath.Separator)) {
		return ""
	}
	return target
}

// Backup copies the live config to backups/config.<ts>.<reason>.json.
func (m *Manager) Backup(reason string) string {
	src := m.S.SingBoxConfigPath()
	if _, err := os.Stat(src); err != nil {
		return ""
	}
	stamp := time.Now().Format("20060102-150405")
	safeReason := truncate(reasonSanitizer.ReplaceAllString(reason, "-"), 24)
	if safeReason == "" {
		safeReason = "change"
	}
	raw, err := os.ReadFile(src)
	if err != nil {
		return ""
	}
	// Keep the public filename contract while avoiding same-second backup
	// collisions (which previously overwrote the earlier recovery point).
	for suffix := 1; suffix < 1000; suffix++ {
		reasonPart := safeReason
		if suffix > 1 {
			reasonPart = truncate(fmt.Sprintf("%s-%d", safeReason, suffix), 64)
		}
		name := fmt.Sprintf("config.%s.%s.json", stamp, reasonPart)
		dst := filepath.Join(m.BackupDir(), name)
		file, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if os.IsExist(err) {
			continue
		}
		if err != nil {
			return ""
		}
		_, writeErr := file.Write(raw)
		if writeErr == nil {
			writeErr = file.Sync()
		}
		closeErr := file.Close()
		if writeErr != nil || closeErr != nil {
			_ = os.Remove(dst)
			return ""
		}
		_ = os.Chmod(dst, 0o600)
		m.pruneBackups()
		return name
	}
	return ""
}

func fileModeOf(path string) os.FileMode {
	info, err := os.Stat(path)
	if err != nil {
		return 0o600
	}
	return info.Mode().Perm()
}

func truncate(text string, max int) string {
	runes := []rune(text)
	if len(runes) <= max {
		return text
	}
	return string(runes[:max])
}

func (m *Manager) pruneBackups() {
	keep := m.S.Int("backup_keep", 30)
	entries, err := os.ReadDir(m.BackupDir())
	if err != nil {
		return
	}
	var names []string
	for _, entry := range entries {
		if matchBackupName(entry.Name()) {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	if keep <= 0 {
		return
	}
	if len(names) <= keep {
		return
	}
	for _, name := range names[:len(names)-keep] {
		_ = os.Remove(filepath.Join(m.BackupDir(), name))
	}
}

func matchBackupName(name string) bool {
	// config.*.json
	if !strings.HasPrefix(name, "config.") || !strings.HasSuffix(name, ".json") {
		return false
	}
	return len(name) > len("config..json")
}

// BackupInfo mirrors the list_backups entries.
type BackupInfo struct {
	Name  string
	Size  int64
	MTime int64
}

// ListBackups returns backups newest-first.
func (m *Manager) ListBackups() []BackupInfo {
	entries, err := os.ReadDir(m.BackupDir())
	if err != nil {
		return nil
	}
	var out []BackupInfo
	for _, entry := range entries {
		if !matchBackupName(entry.Name()) {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		out = append(out, BackupInfo{Name: entry.Name(), Size: info.Size(), MTime: info.ModTime().Unix()})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name > out[j].Name })
	return out
}

// Check runs `sing-box check` against a temp copy whose cache_file points to
// /tmp, so the service's cache.db is never touched.
func (m *Manager) Check(cfg *jsonx.OrderMap) (bool, string) {
	probe := cfg.Clone()
	if experimental, ok := probe.Get("experimental"); ok {
		if expMap, ok := experimental.(*jsonx.OrderMap); ok {
			if cache, ok := expMap.Get("cache_file"); ok {
				if cacheMap, ok := cache.(*jsonx.OrderMap); ok {
					if path, ok := cacheMap.Get("path"); ok && path != nil && path != "" {
						cacheMap.Set("path", "/tmp/sing-box-panel-check-cache.db")
					}
				}
			}
		}
	}
	tmp, err := os.CreateTemp("", "sing-box-panel-check-*.json")
	if err != nil {
		return false, err.Error()
	}
	tmpPath := tmp.Name()
	defer func() { _ = os.Remove(tmpPath) }()
	if _, err := tmp.WriteString(m.S.DumpSingBoxConfig(probe)); err != nil {
		tmp.Close()
		return false, err.Error()
	}
	tmp.Close()
	_ = os.Chmod(tmpPath, 0o600)
	rc, out, e := sysutil.Run(m.S.String("sing_box_bin"), []string{"check", "-c", tmpPath}, 60*time.Second)
	if rc == 0 {
		return true, firstNonEmpty(e, out, "check 通过")
	}
	return false, strings.TrimSpace(firstNonEmpty(e, out, fmt.Sprintf("check 退出码 %d", rc)))
}

// Apply ports ConfigManager.apply(): check → backup → atomic replace →
// restart → health check → rollback on failure. The replacement inherits the
// live file's mode minus group/other write bits (the Python build wrote 0644).
func (m *Manager) Apply(newCfg *jsonx.OrderMap, reason string, restart bool) *jsonx.OrderMap {
	return m.apply(newCfg, m.S.DumpSingBoxConfig(newCfg), reason, restart)
}

// ApplyText validates cfg but writes text verbatim. A parse+dump round-trip
// drops JSONC comments and reformats the file, so edits that started from the
// live text use this instead of Apply.
func (m *Manager) ApplyText(text string, cfg *jsonx.OrderMap, reason string, restart bool) *jsonx.OrderMap {
	if strings.TrimSpace(text) == "" {
		return errResult("配置内容为空")
	}
	return m.apply(cfg, text, reason, restart)
}

func (m *Manager) apply(cfg *jsonx.OrderMap, text, reason string, restart bool) *jsonx.OrderMap {
	m.mu.Lock()
	defer m.mu.Unlock()

	okc, msg := m.Check(cfg)
	if !okc {
		return errResult(fmt.Sprintf("配置校验未通过，未做任何改动：%s", msg))
	}

	target := m.S.SingBoxConfigPath()
	previous := ""
	if !m.S.DryRun {
		raw, readErr := os.ReadFile(target)
		if readErr != nil {
			return errResult(fmt.Sprintf("无法读取当前配置，未做任何改动：%v", readErr))
		}
		previous = string(raw)
	}
	backupName := ""
	if !m.S.DryRun {
		backupName = m.Backup(reason)
		if backupName == "" {
			return errResult("无法创建配置备份，未做任何改动")
		}
	}
	if m.S.DryRun {
		dry, err := os.CreateTemp("", "sing-box-panel-dryrun-*.json")
		if err != nil {
			return errResult(err.Error())
		}
		dryPath := dry.Name()
		if _, err := dry.WriteString(text); err != nil {
			dry.Close()
			return errResult(err.Error())
		}
		dry.Close()
		return okResult(fmt.Sprintf("[dry-run] 校验通过，已写入 %s（未重启）", dryPath), "")
	}

	// Configs contain credentials: preserve owner permissions but remove all
	// group/other access from the replacement.
	mode := fileModeOf(target) &^ 0o077
	if err := writeAtomic(target, []byte(text), mode); err != nil {
		return errResult(err.Error())
	}

	if !restart {
		out := okResult("配置已写入（未重启）", backupName)
		return out
	}

	// reload-first: a unit with ExecReload (sing-box: SIGHUP) re-reads the
	// config without dropping connections. Fall back to a full restart when the
	// unit has no reload, the reload command fails, or the core dies anyway.
	if m.S.String("apply_strategy") != "restart" && m.Service.ReloadSupported() {
		if rc, _, _ := sysutil.Run("systemctl", []string{"reload", m.S.String("service")}, 60*time.Second); rc == 0 {
			if healthy, why := m.Service.WaitHealthy(); healthy {
				return okResult(fmt.Sprintf("配置已热重载，连接未中断（%s）", why), backupName)
			}
		}
	}

	rc, _, e := sysutil.Run("systemctl", []string{"restart", m.S.String("service")}, 60*time.Second)
	if rc != 0 {
		return m.rollback(previous, fmt.Sprintf("重启失败：%s", orCode(e, rc)), backupName)
	}
	healthy, why := m.Service.WaitHealthy()
	if !healthy {
		return m.rollback(previous, why, backupName)
	}
	return okResult(fmt.Sprintf("配置已应用并重启成功（%s）", why), backupName)
}

func (m *Manager) rollback(previous, why, backupName string) *jsonx.OrderMap {
	if previous == "" {
		return errResult(fmt.Sprintf("%s；原配置内容不可用，无法自动回滚（备份 %s）", why, orStr(backupName, "无")))
	}
	if err := writeAtomic(m.S.SingBoxConfigPath(), []byte(previous), fileModeOf(m.S.SingBoxConfigPath())&^0o077); err != nil {
		return errResult(fmt.Sprintf("%s；回滚配置写入失败：%v（备份 %s）", why, err, orStr(backupName, "无")))
	}
	if rc, output, errText := sysutil.Run("systemctl", []string{"restart", m.S.String("service")}, 60*time.Second); rc != 0 {
		return errResult(fmt.Sprintf("%s；配置文件已恢复，但服务回滚重启失败：%s（备份 %s）", why, orCode(firstNonEmpty(errText, output), rc), orStr(backupName, "无")))
	}
	return errResult(fmt.Sprintf("%s；配置文件已恢复到应用前版本（备份 %s）", why, orStr(backupName, "无")))
}

// writeAtomic writes beside the destination, fsyncs the new file, then
// atomically renames it into place. A fixed temporary filename could be
// followed through a symlink or left stale after a crash; CreateTemp avoids
// both problems and the directory sync makes the rename durable on Linux.
func writeAtomic(target string, data []byte, mode os.FileMode) error {
	dir := filepath.Dir(target)
	file, err := os.CreateTemp(dir, "."+filepath.Base(target)+".tmp-*")
	if err != nil {
		return err
	}
	tmp := file.Name()
	defer func() { _ = os.Remove(tmp) }()
	if err := file.Chmod(mode); err != nil {
		_ = file.Close()
		return err
	}
	if _, err := file.Write(data); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp, target); err != nil {
		return err
	}
	directory, err := os.Open(dir)
	if err == nil {
		_ = directory.Sync()
		_ = directory.Close()
	}
	// The rename has committed. A directory fsync failure affects crash
	// durability but must not be reported as though the config was untouched.
	return nil
}

// Restore applies a backup by name. The name is validated first: it is fed to
// Apply(), so an unvalidated one would let a caller read any file on disk and
// have it applied as the live sing-box config.
func (m *Manager) Restore(name string) *jsonx.OrderMap {
	src := m.ResolveBackupPath(name)
	if src == "" {
		return errResult(fmt.Sprintf("非法备份名 %s", name))
	}
	if _, err := os.Stat(src); err != nil {
		return errResult(fmt.Sprintf("找不到备份 %s", name))
	}
	raw, err := os.ReadFile(src)
	if err != nil {
		return errResult(err.Error())
	}
	cfg, err := jsonx.ParseObject(string(raw))
	if err != nil {
		return errResult(fmt.Sprintf("备份内容不是合法 JSON：%v", err))
	}
	return m.Apply(cfg, sanitizeRestoreReason(name), true)
}

func sanitizeRestoreReason(name string) string {
	// Mirror python f"restore-{name}" then the reason sanitizer runs in Backup.
	clean := reasonSanitizer.ReplaceAllString("restore-"+name, "-")
	return truncate(clean, 24)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func orCode(text string, code int) string {
	if text != "" {
		return text
	}
	return fmt.Sprintf("%d", code)
}

func orStr(text, fallback string) string {
	if text != "" {
		return text
	}
	return fallback
}
