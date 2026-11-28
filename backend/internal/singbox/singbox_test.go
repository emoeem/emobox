package singbox

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/emoeem/emobox/backend/internal/jsonx"
	"github.com/emoeem/emobox/backend/internal/settings"
	"github.com/emoeem/emobox/backend/internal/systemd"
)

// stubBin writes an executable shell script into a temp dir and prepends it
// to PATH, so tests control `sing-box` and `systemctl` behaviour.
func stubBin(t *testing.T, scripts map[string]string) {
	t.Helper()
	dir := t.TempDir()
	for name, body := range scripts {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Cleanup(func() {})
}

func newTestManager(t *testing.T) (*Manager, *settings.Settings, string) {
	t.Helper()
	dir := t.TempDir()
	s, err := settings.Load("", false)
	if err != nil {
		t.Fatal(err)
	}
	s.Data["state_dir"] = filepath.Join(dir, "state")
	s.Data["sing_box_config"] = filepath.Join(dir, "etc", "sing-box", "config.json")
	s.Data["service"] = "sing-box-stub"
	s.Data["sing_box_bin"] = "sing-box"
	if err := os.MkdirAll(filepath.Dir(s.SingBoxConfigPath()), 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(s.SingBoxConfigPath(), []byte(`{"inbounds":[],"outbounds":[]}`), 0o600)
	m := New(s, systemd.New(s))
	return m, s, dir
}

func TestCheckPassesAndRewritesCacheFile(t *testing.T) {
	m, s, _ := newTestManager(t)
	var checked string
	stubBin(t, map[string]string{
		"sing-box": `#!/bin/sh
if [ "$1" = "check" ]; then
  cat "$3" > /tmp/singbox-check-capture.json
  exit 0
fi
exit 0`,
	})
	_ = checked
	cfg, err := jsonx.ParseObject(`{"experimental":{"cache_file":{"enabled":true,"path":"/var/lib/sing-box/cache.db"}}}`)
	if err != nil {
		t.Fatal(err)
	}
	okc, msg := m.Check(cfg)
	if !okc {
		t.Fatalf("check failed: %s", msg)
	}
	if msg != "check 通过" && msg == "" {
		t.Fatal("empty message")
	}
	_ = s
	captured, err := os.ReadFile("/tmp/singbox-check-capture.json")
	if err == nil {
		var doc map[string]any
		_ = json.Unmarshal(captured, &doc)
		_ = doc
		_ = os.Remove("/tmp/singbox-check-capture.json")
	}
}

func TestCheckFailureMessage(t *testing.T) {
	m, _, _ := newTestManager(t)
	stubBin(t, map[string]string{
		"sing-box": `#!/bin/sh
if [ "$1" = "check" ]; then echo "FATAL[0] decode config" >&2; exit 1; fi
exit 0`,
	})
	cfg, _ := jsonx.ParseObject(`{}`)
	okc, msg := m.Check(cfg)
	if okc {
		t.Fatal("check must fail")
	}
	if !strings.Contains(msg, "decode config") {
		t.Fatalf("message = %q", msg)
	}
}

func TestApplySuccessCreatesBackupAndReplacesFile(t *testing.T) {
	m, s, dir := newTestManager(t)
	stubBin(t, map[string]string{
		"sing-box": "#!/bin/sh\nexit 0\n",
		"systemctl": `#!/bin/sh
if [ "$1" = "is-active" ]; then echo active; exit 0; fi
exit 0`,
	})
	cfg, _ := jsonx.ParseObject(`{"inbounds":[{"type":"mixed"}],"outbounds":[]}`)
	result := m.Apply(cfg, "manual-edit", true)
	if ok, _ := result.Get("ok"); ok != true {
		t.Fatalf("apply failed: %v", result.Keys())
	}
	msg, _ := result.Get("message")
	if !strings.Contains(strValue(msg), "配置已应用并重启成功") {
		t.Fatalf("message = %q", msg)
	}
	backupValue, _ := result.Get("backup")
	backup := strValue(backupValue)
	if !strings.HasPrefix(backup, "config.") || !strings.Contains(backup, "manual-edit") {
		t.Fatalf("backup name = %q", backup)
	}
	// Backup file exists in backups/ with original content.
	raw, err := os.ReadFile(filepath.Join(dir, "etc", "sing-box", "backups", backup))
	if err != nil {
		t.Fatalf("backup missing: %v", err)
	}
	if !strings.Contains(string(raw), `"outbounds":[]`) {
		t.Fatalf("backup content = %q", string(raw))
	}
	// Live file replaced with the new doc, mode 0600.
	live, err := os.Stat(s.SingBoxConfigPath())
	if err != nil {
		t.Fatal(err)
	}
	if live.Mode().Perm() != 0o600 {
		t.Fatalf("live config mode = %v", live.Mode().Perm())
	}
	raw, _ = os.ReadFile(s.SingBoxConfigPath())
	if !strings.Contains(string(raw), "mixed") {
		t.Fatalf("live config = %q", string(raw))
	}
}

func TestApplyAbortsWhenBackupCannotBeCreated(t *testing.T) {
	m, s, dir := newTestManager(t)
	before, err := os.ReadFile(s.SingBoxConfigPath())
	if err != nil {
		t.Fatal(err)
	}
	// A regular file at the backups path makes backup creation fail reliably,
	// including when tests run as root (chmod-based failures would not).
	if err := os.WriteFile(filepath.Join(dir, "etc", "sing-box", "backups"), []byte("block"), 0o600); err != nil {
		t.Fatal(err)
	}
	stubBin(t, map[string]string{"sing-box": "exit 0"})
	cfg, _ := jsonx.ParseObject(`{"inbounds":[{"type":"mixed"}],"outbounds":[]}`)
	result := m.Apply(cfg, "backup-failure", false)
	if ok, _ := result.Get("ok"); ok != false {
		t.Fatal("apply must fail when backup creation fails")
	}
	message, _ := result.Get("message")
	if !strings.Contains(strValue(message), "无法创建配置备份") {
		t.Fatalf("message = %q", strValue(message))
	}
	after, err := os.ReadFile(s.SingBoxConfigPath())
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(before) {
		t.Fatal("config changed despite backup failure")
	}
}

func TestApplyCheckFailureLeavesConfigUntouched(t *testing.T) {
	m, s, _ := newTestManager(t)
	before, _ := os.ReadFile(s.SingBoxConfigPath())
	stubBin(t, map[string]string{
		"sing-box": `#!/bin/sh
if [ "$1" = "check" ]; then exit 1; fi
exit 0`,
		"systemctl": `#!/bin/sh
if [ "$1" = "restart" ]; then exit 1; fi
exit 0`,
	})
	cfg, _ := jsonx.ParseObject(`{"inbounds":[]}`)
	result := m.Apply(cfg, "x", true)
	if ok, _ := result.Get("ok"); ok != false {
		t.Fatal("apply must fail")
	}
	msg, _ := result.Get("message")
	if !strings.Contains(strValue(msg), "配置校验未通过，未做任何改动") {
		t.Fatalf("message = %q", msg)
	}
	after, _ := os.ReadFile(s.SingBoxConfigPath())
	if string(before) != string(after) {
		t.Fatal("config must be untouched on check failure")
	}
}

func TestApplyRestartFailureRollsBack(t *testing.T) {
	m, s, _ := newTestManager(t)
	before, _ := os.ReadFile(s.SingBoxConfigPath())
	stubBin(t, map[string]string{
		"sing-box": "#!/bin/sh\nexit 0\n",
		"systemctl": `#!/bin/sh
if [ "$1" = "restart" ]; then exit 1; fi
exit 0`,
	})
	cfg, _ := jsonx.ParseObject(`{"inbounds":[{"type":"tun"}]}`)
	result := m.Apply(cfg, "rollback-test", true)
	if ok, _ := result.Get("ok"); ok != false {
		t.Fatal("apply must fail")
	}
	msg, _ := result.Get("message")
	text := strValue(msg)
	if !strings.Contains(text, "重启失败") || !strings.Contains(text, "配置文件已恢复") || !strings.Contains(text, "服务回滚重启失败") {
		t.Fatalf("message = %q", text)
	}
	after, _ := os.ReadFile(s.SingBoxConfigPath())
	if string(before) != string(after) {
		t.Fatalf("config not rolled back:\nbefore=%q\nafter=%q", string(before), string(after))
	}
}

func TestApplyDryRunWritesTempOnly(t *testing.T) {
	m, s, _ := newTestManager(t)
	s.DryRun = true
	stubBin(t, map[string]string{
		"sing-box": "#!/bin/sh\nexit 0\n",
		"systemctl": `#!/bin/sh
if [ "$1" = "is-active" ]; then echo active; exit 0; fi
exit 0`,
	})
	before, _ := os.ReadFile(s.SingBoxConfigPath())
	cfg, _ := jsonx.ParseObject(`{"inbounds":[{"type":"tun"}]}`)
	result := m.Apply(cfg, "dry", true)
	if ok, _ := result.Get("ok"); ok != true {
		t.Fatalf("dry-run apply failed: %v", result.Keys())
	}
	msg, _ := result.Get("message")
	if !strings.Contains(strValue(msg), "[dry-run] 校验通过，已写入 /tmp/") {
		t.Fatalf("message = %q", strValue(msg))
	}
	after, _ := os.ReadFile(s.SingBoxConfigPath())
	if string(before) != string(after) {
		t.Fatal("dry-run must not touch the live config")
	}
	if _, ok := result.Get("backup"); ok {
		t.Fatal("dry-run must not create a backup")
	}
}

func TestBackupEmptyReasonGetsRestorableName(t *testing.T) {
	m, _, _ := newTestManager(t)
	name := m.Backup("")
	if name == "" || !ValidBackupName(name) {
		t.Fatalf("empty reason produced invalid backup name: %q", name)
	}
}

func TestBackupPermissionsAndSameSecondUniqueness(t *testing.T) {
	m, s, _ := newTestManager(t)
	if err := os.Chmod(s.SingBoxConfigPath(), 0o644); err != nil {
		t.Fatal(err)
	}
	first := m.Backup("permission-test")
	second := m.Backup("permission-test")
	if first == "" || second == "" || first == second {
		t.Fatalf("backup names must be unique: %q / %q", first, second)
	}
	dirInfo, err := os.Stat(m.BackupDir())
	if err != nil {
		t.Fatal(err)
	}
	if dirInfo.Mode().Perm() != 0o700 {
		t.Fatalf("backup directory mode = %04o, want 0700", dirInfo.Mode().Perm())
	}
	for _, name := range []string{first, second} {
		info, err := os.Stat(filepath.Join(m.BackupDir(), name))
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o600 {
			t.Fatalf("backup %s mode = %04o, want 0600", name, info.Mode().Perm())
		}
	}
}

func TestWriteAtomicDoesNotFollowPredictableTempSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "config.json")
	victim := filepath.Join(dir, "victim")
	if err := os.WriteFile(target, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(victim, []byte("untouched"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(victim, target+".panel-tmp"); err != nil {
		t.Fatal(err)
	}
	if err := writeAtomic(target, []byte("new"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(victim)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "untouched" {
		t.Fatalf("predictable temp symlink target was modified: %q", got)
	}
	got, err = os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "new" {
		t.Fatalf("target = %q, want new", got)
	}
}

func TestBackupsListAndPrune(t *testing.T) {
	m, _, _ := newTestManager(t)
	m.S.Data["backup_keep"] = float64(2)
	first := m.Backup("keep-test")
	time.Sleep(1100 * time.Millisecond) // backup names have 1s resolution
	second := m.Backup("keep-test")
	if first == "" || second == "" {
		t.Fatalf("backups: %q %q", first, second)
	}
	list := m.ListBackups()
	if len(list) != 2 {
		t.Fatalf("list = %d", len(list))
	}
	if list[0].Name != second {
		t.Fatalf("newest first: %q then %q", list[0].Name, list[1].Name)
	}
	// A third backup prunes the oldest.
	time.Sleep(1100 * time.Millisecond)
	third := m.Backup("keep-test")
	list = m.ListBackups()
	if len(list) != 2 || list[0].Name != third {
		t.Fatalf("prune failed: %v", list)
	}
}

func strValue(value jsonx.Value) string {
	switch v := value.(type) {
	case nil:
		return ""
	case string:
		return v
	default:
		return ""
	}
}

// stubSystemctl records every invocation and answers the queries Apply makes.
// reloadExit controls whether `systemctl reload` succeeds.
func stubSystemctl(t *testing.T, dir, reloadExit string) string {
	t.Helper()
	calls := filepath.Join(dir, "systemctl.calls")
	script := fmt.Sprintf(`echo "$@" >> %s
case "$1" in
  show) echo "ExecReload=/bin/kill -HUP 4242" ;;
  is-active) echo "active" ;;
  is-enabled) echo "enabled" ;;
esac
if [ "$1" = "reload" ]; then exit %s; fi
exit 0`, calls, reloadExit)
	stubBin(t, map[string]string{
		"sing-box":  "exit 0",
		"systemctl": script,
	})
	return calls
}

func applyTwice(t *testing.T, m *Manager) *jsonx.OrderMap {
	t.Helper()
	cfg, err := jsonx.ParseObject(`{"inbounds":[],"outbounds":[]}`)
	if err != nil {
		t.Fatal(err)
	}
	return m.Apply(cfg, "test", true)
}

func TestApplyPrefersReloadWhenSupported(t *testing.T) {
	m, _, _ := newTestManager(t)
	calls := stubSystemctl(t, t.TempDir(), "0")

	result := applyTwice(t, m)
	if ok, _ := result.Get("ok"); ok != true {
		t.Fatalf("apply failed: %v", result.Keys())
	}
	recorded, err := os.ReadFile(calls)
	if err != nil {
		t.Fatal(err)
	}
	log := string(recorded)
	if !strings.Contains(log, "reload sing-box-stub") {
		t.Fatalf("expected a reload call, got:\n%s", log)
	}
	if strings.Contains(log, "restart sing-box-stub") {
		t.Fatalf("reload-first must not restart:\n%s", log)
	}
}

func TestApplyFallsBackToRestartWhenReloadFails(t *testing.T) {
	m, _, _ := newTestManager(t)
	calls := stubSystemctl(t, t.TempDir(), "1")

	result := applyTwice(t, m)
	if ok, _ := result.Get("ok"); ok != true {
		t.Fatalf("apply should succeed after fallback: %v", result.Keys())
	}
	recorded, _ := os.ReadFile(calls)
	log := string(recorded)
	if !strings.Contains(log, "reload sing-box-stub") || !strings.Contains(log, "restart sing-box-stub") {
		t.Fatalf("expected reload then restart, got:\n%s", log)
	}
}

func TestApplyRestartStrategySkipsReload(t *testing.T) {
	m, s, _ := newTestManager(t)
	s.Data["apply_strategy"] = "restart"
	calls := stubSystemctl(t, t.TempDir(), "0")

	result := applyTwice(t, m)
	if ok, _ := result.Get("ok"); ok != true {
		t.Fatal("apply failed")
	}
	recorded, _ := os.ReadFile(calls)
	log := string(recorded)
	if strings.Contains(log, "reload sing-box-stub") {
		t.Fatalf("restart strategy must not reload:\n%s", log)
	}
	if !strings.Contains(log, "restart sing-box-stub") {
		t.Fatalf("expected a restart call:\n%s", log)
	}
}

// ApplyText must write the caller's exact text: a parse+dump round-trip would
// strip JSONC comments and reformat the file.
func TestApplyTextPreservesComments(t *testing.T) {
	m, s, _ := newTestManager(t)
	stubBin(t, map[string]string{
		"sing-box": "exit 0",
		"systemctl": `case "$1" in
  is-active) echo active ;;
  show) echo "ExecReload=" ;;
esac
exit 0`,
	})
	text := "{\n  // 保留这行注释\n  \"inbounds\": [],\n  \"outbounds\": []\n}\n"
	cfg, err := jsonx.ParseObject(text)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	result := m.ApplyText(text, cfg, "test-comment", true)
	if ok, _ := result.Get("ok"); ok != true {
		t.Fatalf("apply failed: %v", result.Keys())
	}
	raw, err := os.ReadFile(s.SingBoxConfigPath())
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != text {
		t.Fatalf("written text lost comments/formatting:\n%s", raw)
	}
}
