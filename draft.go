package aiusagepolicyprovenance

import (
	"fmt"
	"strings"
)

// Section is one section of a drafted policy.
type Section struct {
	// ID is a stable machine-readable section identifier.
	ID string `json:"id"`

	// Title is the section heading.
	Title string `json:"title"`

	// Body is the section text in Markdown.
	Body string `json:"body"`
}

// Document is a drafted policy.
type Document struct {
	// Title is the document title.
	Title string `json:"title"`

	// Notice carries the not-legal-advice and internal-policy statements.
	Notice string `json:"notice"`

	// RegulationVerified is the date the regulatory context was last verified.
	RegulationVerified string `json:"regulation_verified"`

	// Profile states the team size and risk level the draft was tailored to.
	Profile string `json:"profile"`

	// Sections holds the six policy sections.
	Sections []Section `json:"sections"`

	// Findings is always empty for a draft.
	Findings []Finding `json:"findings"`
}

func bullets(items []string) string {
	lines := make([]string, 0, len(items))
	for _, item := range items {
		line := "- " + item
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

func reviewBySize(size string) string {
	switch size {
	case "medium":
		return "One human reviewer approves every AI-assisted change, and a code owner approves changes in sensitive areas."
	case "large":
		return "Two human reviewers approve every AI-assisted change, one of them a code owner of the touched area."
	default:
		return "At least one human reviewer other than the author approves every AI-assisted change."
	}
}

// Draft builds the six-section policy for the given profile. The same input
// always yields the same document.
func Draft(p Policy) Document {
	p = withDefaults(p)
	tools := "the AI assistants approved by the policy owner"
	if len(p.Tools) > 0 {
		tools = strings.Join(p.Tools, ", ")
	}
	permitted := []string{
		"Permitted: drafting code and tests, explaining code, suggesting refactors and drafting documentation on code the team owns.",
		"Not permitted: using unapproved tools or personal accounts for team work.",
	}
	if p.Risk == "high" {
		permitted = append(permitted, "High risk: assistants do not author security-critical code (authentication, cryptography, payments) unless the extra review below is done.")
	}
	prohibited := []string{
		"secrets, credentials, API keys and tokens",
		"personal data of customers or employees",
		"confidential customer or partner material covered by contract",
	}
	prohibited = append(prohibited, p.ProhibitedData...)
	review := []string{
		"Human review is required before merge.",
		reviewBySize(p.Size),
		"The author is accountable for every line and has read and understood it before requesting review.",
	}
	switch p.Risk {
	case "high":
		review = append(review, "Changes in security-sensitive code (authentication, cryptography, payments, personal data) also need a security review before merge.")
	case "medium":
		review = append(review, "Reviewers check tests, licences and new dependencies suggested by the assistant.")
	}
	trace := []string{
		"Commit trailer: `AI-Assisted-By: <tool>` on every commit with AI-assisted content.",
		"PR label: `ai-assisted`.",
		"PR template: an `AI usage` field (none, assisted, generated).",
		"Provenance is declared by the author; this policy does not detect AI-generated code automatically.",
	}
	exceptions := "No exceptions are recorded. Any exception needs written approval from the policy owner."
	if len(p.Exceptions) > 0 {
		exceptions = bullets(p.Exceptions)
	}
	owner := strings.TrimSpace(p.Owner)
	if owner == "" {
		owner = "TBD (assign before publishing)"
	}
	date := strings.TrimSpace(p.ReviewDate)
	if date == "" {
		date = "TBD (set before publishing)"
	}
	ownership := []string{
		"Policy owner: " + owner,
		"Version: " + p.Version,
		"Review date: " + date,
	}
	bodies := []Section{
		{ID: "permitted-uses", Title: "Permitted uses", Body: "Approved tools: " + tools + ".\n\n" + bullets(permitted)},
		{ID: "prohibited-data", Title: "Prohibited data", Body: "Never send the following to an AI assistant:\n\n" + bullets(prohibited)},
		{ID: "human-review", Title: "Human review", Body: bullets(review)},
		{ID: "traceability", Title: "Traceability", Body: bullets(trace)},
		{ID: "exceptions", Title: "Exceptions", Body: exceptions},
		{ID: "ownership", Title: "Ownership and review", Body: bullets(ownership)},
	}
	return Document{
		Title:              "AI usage policy - " + p.Team,
		Notice:             NoticeNotLegalAdvice + " " + NoticeInternal,
		RegulationVerified: RegulationVerified,
		Profile:            fmt.Sprintf("Team size: %s. Risk level: %s.", p.Size, p.Risk),
		Sections:           bodies,
		Findings:           []Finding{},
	}
}

// Markdown renders the document as Markdown.
func (d Document) Markdown() string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n> %s Regulation last verified: %s.\n\n%s\n\n", d.Title, d.Notice, d.RegulationVerified, d.Profile)
	for i, s := range d.Sections {
		number := i + 1
		fmt.Fprintf(&b, "## %d. %s\n\n%s\n\n", number, s.Title, s.Body)
	}
	return strings.TrimRight(b.String(), "\n") + "\n"
}

// JSON renders the document as indented JSON with sections[] and findings[].
func (d Document) JSON() string {
	return toJSON(d)
}
