package aiusagepolicyprovenance_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDocsAndFormatLiterals(t *testing.T) {
	for _, p := range []string{"docs/usage.md", "docs/rules.md"} {
		data, err := os.ReadFile(filepath.FromSlash(p))
		if err != nil || len(data) == 0 {
			t.Fatalf("%s missing or empty: %v", p, err)
		}
	}
	code, out, _ := run("rules", "--format", "md")
	if code != 0 || out == "" {
		t.Fatalf("--format md failed: %d", code)
	}
}

// The public Lite skill must not point at private pack paths.
func TestLiteSkillDoesNotReferencePro(t *testing.T) {
	skill, err := os.ReadFile(filepath.Join("skill", "ai-usage-policy-provenance", "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"pro/ai-usage-policy-provenance/", "pro/listing.md", "templates/report.md"} {
		if strings.Contains(string(skill), s) {
			t.Fatalf("skill/ai-usage-policy-provenance/SKILL.md must not mention %s", s)
		}
	}
}
