package store

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInitializeCreatesWorkspace(t *testing.T) {
	home := filepath.Join(t.TempDir(), "workspace")
	if err := Initialize(home); err != nil { t.Fatalf("Initialize() error = %v", err) }
	for _, path := range []string{filepath.Join(home, "sem.db"), filepath.Join(home, "evidence", "sha256"), filepath.Join(home, "staging")} {
		if _, err := os.Stat(path); err != nil { t.Errorf("expected path %q: %v", path, err) }
	}
}

func TestDefaultHomeHonorsEnvironment(t *testing.T) {
	expected := filepath.Join(t.TempDir(), "custom-home")
	t.Setenv("SCARYNET_HOME", expected)
	got, err := DefaultHome()
	if err != nil { t.Fatal(err) }
	abs, err := filepath.Abs(expected)
	if err != nil { t.Fatal(err) }
	if got != abs { t.Fatalf("DefaultHome() = %q, want %q", got, abs) }
}
