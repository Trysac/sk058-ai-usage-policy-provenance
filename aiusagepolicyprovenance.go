package aiusagepolicyprovenance

import "fmt"

// NoticeNotLegalAdvice is the short disclaimer carried by every generated report.
const NoticeNotLegalAdvice = "Not legal advice."

// NoticeInternal states the nature of the generated policy.
const NoticeInternal = "This is an internal team policy, not a legal obligation, certification or statement of conformity."

// RegulationVerified is the date the regulatory context was last verified.
const RegulationVerified = "2026-12-03"

// MaxPolicyBytes is the size limit for a policy file given to draft.
const MaxPolicyBytes = 64 * 1024

// MaxFileBytes is the size limit for every file read by check.
const MaxFileBytes = 1 << 20

// MaxListItems is the limit of items in one policy list.
const MaxListItems = 200

// CodeUsage is the error code for command line misuse.
const CodeUsage = "usage"

// CodeNotFound is the error code for a missing or unreadable file or directory.
const CodeNotFound = "not_found"

// CodeTooLarge is the error code for input above a size limit.
const CodeTooLarge = "too_large"

// CodeInvalidYAML is the error code for malformed policy YAML.
const CodeInvalidYAML = "invalid_yaml"

// CodeInvalidPolicy is the error code for a well-formed policy with invalid values.
const CodeInvalidPolicy = "invalid_policy"

// Rule identifiers.
const RuleNoPolicy = "SK058-R01"

// RuleNoProhibitedData is reported when the policy lists no prohibited data.
const RuleNoProhibitedData = "SK058-R02"

// RuleNoHumanReview is reported when the policy has no human review rule.
const RuleNoHumanReview = "SK058-R03"

// RuleNoProvenance is reported when the policy has no provenance convention.
const RuleNoProvenance = "SK058-R04"

// RulePRTemplate is reported when the PR template lacks an AI usage field.
const RulePRTemplate = "SK058-R05"

// RuleNoOwner is reported when the policy names no owner.
const RuleNoOwner = "SK058-R06"

// RuleNoReviewDate is reported when the policy has no valid review date.
const RuleNoReviewDate = "SK058-R07"

// Error is the single error type of the library.
type Error struct {
	// Code is a stable machine-readable identifier.
	Code string

	// Message is a short description; it never holds more than 200 characters.
	Message string
}

// Error implements the error interface.
func (e *Error) Error() string {
	return e.Code + ": " + e.Message
}

func newError(code, format string, args ...any) *Error {
	return &Error{Code: code, Message: clip(fmt.Sprintf(format, args...), 200)}
}

func clip(s string, limit int) string {
	r := []rune(s)
	if len(r) <= limit {
		return s
	}
	cut := limit - 3
	return string(r[:cut]) + "..."
}

// Rule describes one check rule.
type Rule struct {
	// ID is the rule identifier, for example SK058-R01.
	ID string `json:"id"`

	// Title is a short description of the rule.
	Title string `json:"title"`
}

var rules = []Rule{
	{ID: RuleNoPolicy, Title: "No published AI usage policy"},
	{ID: RuleNoProhibitedData, Title: "No list of prohibited data"},
	{ID: RuleNoHumanReview, Title: "No human review rule"},
	{ID: RuleNoProvenance, Title: "No provenance convention"},
	{ID: RulePRTemplate, Title: "PR template without AI usage field"},
	{ID: RuleNoOwner, Title: "No policy owner"},
	{ID: RuleNoReviewDate, Title: "No valid review date"},
}

// Rules returns every rule in a stable order.
func Rules() []Rule {
	out := make([]Rule, len(rules))
	copy(out, rules)
	return out
}

// Finding is one rule violation found by Check.
type Finding struct {
	// Rule is the rule identifier.
	Rule string `json:"rule"`

	// Severity is always error.
	Severity string `json:"severity"`

	// File is the slash-separated path relative to the checked directory.
	File string `json:"file"`

	// Line is the 1-based line of the finding.
	Line int `json:"line"`

	// Message describes the problem.
	Message string `json:"message"`
}

func newFinding(rule, file, message string) Finding {
	return Finding{Rule: rule, Severity: "error", File: file, Line: 1, Message: message}
}
