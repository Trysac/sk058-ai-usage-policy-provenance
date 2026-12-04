package aiusagepolicyprovenance_test

import (
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	aipp "github.com/Trysac/sk058-ai-usage-policy-provenance"
)

func needTools(t *testing.T) string {
	t.Helper()
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("sh not available")
	}
	for _, tool := range []string{"grep", "sed", "awk", "tr", "dirname"} {
		if _, lerr := exec.LookPath(tool); lerr != nil {
			t.Skip(tool + " not available")
		}
	}
	return sh
}

func exitCode(err error) int {
	var ee *exec.ExitError
	if err == nil {
		return 0
	}
	if errors.As(err, &ee) {
		return ee.ExitCode()
	}
	return -1
}

// The Lite script must report exactly what the CLI reports, for every rule case.
func TestLiteScriptMatchesCLI(t *testing.T) {
	sh := needTools(t)
	script := filepath.Join("skill", "ai-usage-policy-provenance", "scripts", "check.sh")
	for _, tc := range ruleCases() {
		t.Run(tc.name, func(t *testing.T) {
			dir := writeTree(t, tc.files)
			findings, err := aipp.Check(dir)
			if err != nil {
				t.Fatal(err)
			}
			var want strings.Builder
			for _, f := range findings {
				fmt.Fprintf(&want, "%s:%d: %s %s\n", f.File, f.Line, f.Rule, f.Message)
			}
			out, runErr := exec.Command(sh, script, dir).Output()
			wantCode := 0
			if len(findings) > 0 {
				wantCode = 1
			}
			if exitCode(runErr) != wantCode {
				t.Fatalf("exit code %d, want %d", exitCode(runErr), wantCode)
			}
			if string(out) != want.String() {
				t.Fatalf("script output:\n%s\nwant:\n%s", out, want.String())
			}
		})
	}
}

func TestLiteScriptUsageErrors(t *testing.T) {
	sh := needTools(t)
	script := filepath.Join("skill", "ai-usage-policy-provenance", "scripts", "check.sh")
	dir := writeTree(t, map[string]string{})
	missing := filepath.Join(dir, "nope")
	for _, args := range [][]string{{}, {dir, dir}, {missing}} {
		cmd := exec.Command(sh, append([]string{script}, args...)...)
		if code := exitCode(cmd.Run()); code != 2 {
			t.Fatalf("%v: exit code %d, want 2", args, code)
		}
	}
}
