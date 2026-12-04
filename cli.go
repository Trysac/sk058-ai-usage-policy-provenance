package aiusagepolicyprovenance

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

const usageText = "usage:\n  aipolicy draft <ai-policy.yaml> [--format md|json]\n  aipolicy check <dir> [--format json|md]\n  aipolicy rules [--format json|md]\n"

const toolName = "ai-usage-policy-provenance"

type checkReport struct {
	Tool string `json:"tool"`

	Notice string `json:"notice"`

	RegulationVerified string `json:"regulation_verified"`

	Findings []Finding `json:"findings"`
}

type rulesReport struct {
	Tool string `json:"tool"`

	Rules []Rule `json:"rules"`
}

func toJSON(v any) string {
	out, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return "{}\n"
	}
	return string(out) + "\n"
}

func usageError(stderr io.Writer, message string) int {
	fmt.Fprintf(stderr, "error: %s\n%s", message, usageText)
	return 2
}

func fail(stderr io.Writer, err error) int {
	fmt.Fprintf(stderr, "error: %v\n", err)
	return 2
}

func parseArgs(args []string) ([]string, string, error) {
	var positional []string
	format := ""
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--format":
			next := i + 1
			if next >= len(args) {
				return nil, "", fmt.Errorf("--format needs a value")
			}
			format = args[next]
			i = next
		case strings.HasPrefix(a, "--format="):
			format = strings.TrimPrefix(a, "--format=")
		case strings.HasPrefix(a, "-"):
			return nil, "", fmt.Errorf("unknown flag %s", clip(a, 40))
		default:
			positional = append(positional, a)
		}
	}
	if format != "" && format != "json" && format != "md" {
		return nil, "", fmt.Errorf("unknown format %s (use json or md)", clip(format, 40))
	}
	return positional, format, nil
}

// Run executes the command line (without the program name) and returns the
// process exit code: 0 without findings, 1 with findings, 2 on a usage error.
// It reads only the files named by the arguments and never touches the network
// or the environment.
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		return usageError(stderr, "missing command")
	}
	command := args[0]
	switch command {
	case "-h", "--help", "help":
		fmt.Fprint(stdout, usageText)
		return 0
	case "draft", "check", "rules":
	default:
		msg := "unknown command " + clip(command, 40)
		return usageError(stderr, msg)
	}
	positional, format, err := parseArgs(args[1:])
	if err != nil {
		return usageError(stderr, err.Error())
	}
	switch command {
	case "draft":
		return runDraft(positional, format, stdout, stderr)
	case "check":
		return runCheck(positional, format, stdout, stderr)
	default:
		return runRules(positional, format, stdout, stderr)
	}
}

func runDraft(positional []string, format string, stdout, stderr io.Writer) int {
	if len(positional) != 1 {
		return usageError(stderr, "draft needs exactly one policy file")
	}
	text, err := readLimited(positional[0], MaxPolicyBytes)
	if err != nil {
		return fail(stderr, err)
	}
	p, err := ParsePolicy([]byte(text))
	if err != nil {
		return fail(stderr, err)
	}
	doc := Draft(p)
	if format == "json" {
		fmt.Fprint(stdout, doc.JSON())
	} else {
		fmt.Fprint(stdout, doc.Markdown())
	}
	return 0
}

func runCheck(positional []string, format string, stdout, stderr io.Writer) int {
	if len(positional) != 1 {
		return usageError(stderr, "check needs exactly one directory")
	}
	findings, err := Check(positional[0])
	if err != nil {
		return fail(stderr, err)
	}
	if format == "md" {
		fmt.Fprint(stdout, findingsMarkdown(findings))
	} else {
		report := checkReport{Tool: toolName, Notice: NoticeNotLegalAdvice + " " + NoticeInternal, RegulationVerified: RegulationVerified, Findings: findings}
		fmt.Fprint(stdout, toJSON(report))
	}
	if len(findings) > 0 {
		return 1
	}
	return 0
}

func runRules(positional []string, format string, stdout, stderr io.Writer) int {
	if len(positional) != 0 {
		return usageError(stderr, "rules takes no arguments")
	}
	if format == "md" {
		var b strings.Builder
		b.WriteString("# Rules\n\n| ID | Title |\n|---|---|\n")
		for _, r := range Rules() {
			fmt.Fprintf(&b, "| %s | %s |\n", r.ID, r.Title)
		}
		fmt.Fprint(stdout, b.String())
		return 0
	}
	fmt.Fprint(stdout, toJSON(rulesReport{Tool: toolName, Rules: Rules()}))
	return 0
}

func findingsMarkdown(findings []Finding) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# AI usage policy check\n\n%s %s Regulation last verified: %s.\n\n", NoticeNotLegalAdvice, NoticeInternal, RegulationVerified)
	b.WriteString("Heuristic keyword checks only: a human must review the policy content.\n\n")
	if len(findings) == 0 {
		b.WriteString("No findings.\n")
		return b.String()
	}
	fmt.Fprintf(&b, "Findings: %d\n\n", len(findings))
	for _, f := range findings {
		fmt.Fprintf(&b, "- `%s:%d` **%s** %s\n", f.File, f.Line, f.Rule, f.Message)
	}
	return b.String()
}
