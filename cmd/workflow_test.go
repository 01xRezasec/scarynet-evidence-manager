package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func runCLI(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var output bytes.Buffer
	rootCmd.SetOut(&output)
	rootCmd.SetErr(&output)
	rootCmd.SetArgs(args)
	err := rootCmd.Execute()
	return output.String(), err
}

func valueAfter(t *testing.T, output, prefix string) string {
	t.Helper()
	for _, line := range strings.Split(output, "\n") {
		if strings.HasPrefix(line, prefix) {
			return strings.TrimSpace(strings.TrimPrefix(line, prefix))
		}
	}
	t.Fatalf("output %q does not contain a line prefixed by %q", output, prefix)
	return ""
}

func TestCLIEndToEndWorkflow(t *testing.T) {
	t.Setenv("SCARYNET_HOME", filepath.Join(t.TempDir(), "workspace"))
	t.Cleanup(func() {
		rootCmd.SetArgs(nil)
		rootCmd.SetOut(nil)
		rootCmd.SetErr(nil)
	})

	if output, err := runCLI(t, "init"); err != nil {
		t.Fatalf("init failed: %v; output: %s", err, output)
	}

	caseOutput, err := runCLI(t, "case", "create", "--title", "CLI integration case", "--notes", "temporary test")
	if err != nil {
		t.Fatalf("case create failed: %v; output: %s", err, caseOutput)
	}
	caseID := valueAfter(t, caseOutput, "ID: ")

	source := filepath.Join(t.TempDir(), "evidence.txt")
	sourceContent := []byte("ScaryNet Evidence Manager CLI integration test\n")
	if err := os.WriteFile(source, sourceContent, 0o600); err != nil {
		t.Fatal(err)
	}

	importOutput, err := runCLI(t, "evidence", "add", "--case", caseID, source)
	if err != nil {
		t.Fatalf("evidence add failed: %v; output: %s", err, importOutput)
	}
	evidenceID := valueAfter(t, importOutput, "ID: ")

	if output, err := runCLI(t, "evidence", "verify", evidenceID); err != nil || !strings.Contains(output, "PASS:") {
		t.Fatalf("evidence verify failed: %v; output: %s", err, output)
	}
	if output, err := runCLI(t, "custody", "record", "--evidence", evidenceID, "--action", "transferred", "--note", "CLI integration hand-off"); err != nil {
		t.Fatalf("custody record failed: %v; output: %s", err, output)
	}
	if output, err := runCLI(t, "audit", "list"); err != nil || !strings.Contains(output, "custody.recorded") {
		t.Fatalf("audit list failed: %v; output: %s", err, output)
	}
	if output, err := runCLI(t, "audit"); err != nil || !strings.Contains(output, "PASS: verified") {
		t.Fatalf("audit verification failed: %v; output: %s", err, output)
	}
	if output, err := runCLI(t, "storage", "check"); err != nil || !strings.Contains(output, "Corrupt objects or path mismatches: 0") {
		t.Fatalf("storage check failed: %v; output: %s", err, output)
	}

	destination := filepath.Join(t.TempDir(), "exported-evidence.txt")
	if output, err := runCLI(t, "evidence", "export", evidenceID, destination); err != nil {
		t.Fatalf("evidence export failed: %v; output: %s", err, output)
	}
	exported, err := os.ReadFile(destination)
	if err != nil {
		t.Fatalf("read exported evidence: %v", err)
	}
	if !bytes.Equal(exported, sourceContent) {
		t.Fatalf("exported content mismatch: got %q, want %q", exported, sourceContent)
	}

	if output, err := runCLI(t, "evidence", "export", evidenceID, destination); err == nil {
		t.Fatalf("second export unexpectedly succeeded; output: %s", output)
	}
	after, err := os.ReadFile(destination)
	if err != nil {
		t.Fatalf("read export destination after overwrite attempt: %v", err)
	}
	if !bytes.Equal(after, sourceContent) {
		t.Fatal("existing export destination changed after rejected overwrite")
	}
}
