package settings

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestTokenRejectsSymlink(t *testing.T) {
	t.Setenv("PANEL_TOKEN", "")
	s, err := Load("", false)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	s.Data["state_dir"] = dir
	victim := filepath.Join(dir, "victim")
	if err := os.WriteFile(victim, []byte("do-not-use"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(victim, s.TokenFile()); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Token(); err == nil {
		t.Fatal("Token accepted a symlink")
	}
	raw, err := os.ReadFile(victim)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != "do-not-use" {
		t.Fatalf("symlink target was modified: %q", raw)
	}
}

func TestTokenReadTightensExistingFilePermissions(t *testing.T) {
	t.Setenv("PANEL_TOKEN", "")
	s, err := Load("", false)
	if err != nil {
		t.Fatal(err)
	}
	s.Data["state_dir"] = t.TempDir()
	if err := os.MkdirAll(s.StateDir(), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(s.TokenFile(), []byte("existing-token\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	value, err := s.Token()
	if err != nil {
		t.Fatal(err)
	}
	if value != "existing-token" {
		t.Fatalf("token = %q", value)
	}
	info, err := os.Stat(s.TokenFile())
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("existing token mode = %04o, want 0600", info.Mode().Perm())
	}
}

func TestTokenConcurrentFirstUseIsStable(t *testing.T) {
	t.Setenv("PANEL_TOKEN", "")
	s, err := Load("", false)
	if err != nil {
		t.Fatal(err)
	}
	s.Data["state_dir"] = t.TempDir()

	const workers = 64
	values := make(chan string, workers)
	errs := make(chan error, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			value, err := s.Token()
			if err != nil {
				errs <- err
				return
			}
			values <- value
		}()
	}
	wg.Wait()
	close(values)
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
	var expected string
	for value := range values {
		if expected == "" {
			expected = value
		} else if value != expected {
			t.Fatalf("concurrent Token calls returned different values")
		}
	}
	if expected == "" {
		t.Fatal("token was not created")
	}
	raw, err := os.ReadFile(s.TokenFile())
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != expected+"\n" {
		t.Fatalf("token file does not match returned token")
	}
	info, err := os.Stat(s.TokenFile())
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("token file mode = %04o, want 0600", info.Mode().Perm())
	}
	dirInfo, err := os.Stat(s.StateDir())
	if err != nil {
		t.Fatal(err)
	}
	if dirInfo.Mode().Perm() != 0o700 {
		t.Fatalf("state directory mode = %04o, want 0700", dirInfo.Mode().Perm())
	}
	if filepath.Dir(s.TokenFile()) != s.StateDir() {
		t.Fatal("token path escaped state directory")
	}
}
