package cmd

import (
	"bytes"
	"strings"
	"testing"
)

func TestVersionCommandReportsBuildInformation(t *testing.T) {
	oldVersion, oldCommit, oldBuildDate := version, commit, buildDate
	t.Cleanup(func() {
		version, commit, buildDate = oldVersion, oldCommit, oldBuildDate
		rootCmd.SetArgs(nil)
		rootCmd.SetOut(nil)
	})

	version, commit, buildDate = "1.0.0-rc.1", "abc1234", "2026-12-30T00:00:00Z"
	var output bytes.Buffer
	rootCmd.SetOut(&output)
	rootCmd.SetArgs([]string{"version"})

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("execute version command: %v", err)
	}
	for _, expected := range []string{
		"Version: 1.0.0-rc.1",
		"Commit: abc1234",
		"Build date: 2026-12-30T00:00:00Z",
	} {
		if !strings.Contains(output.String(), expected) {
			t.Errorf("version output %q does not contain %q", output.String(), expected)
		}
	}
}
