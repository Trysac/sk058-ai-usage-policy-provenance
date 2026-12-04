package aiusagepolicyprovenance

import (
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

// Policy is the parsed content of an ai-policy.yaml file.
type Policy struct {
	// Team is the team name.
	Team string

	// Size is small, medium or large.
	Size string

	// Risk is low, medium or high.
	Risk string

	// Owner is the person or role responsible for the policy.
	Owner string

	// ReviewDate is the next review date as YYYY-MM-DD.
	ReviewDate string

	// Version is the policy version.
	Version string

	// Tools lists the approved AI tools.
	Tools []string

	// ProhibitedData lists extra data that must never be sent to an assistant.
	ProhibitedData []string

	// Exceptions lists recorded exceptions.
	Exceptions []string
}

type yamlEntry struct {
	key string

	isList bool

	scalar string

	items []string
}

var yamlKey = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

func stripComment(s string) string {
	var quote rune
	prev := ' '
	for i, r := range s {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
			}
		case (r == '"' || r == '\'') && strings.ContainsRune(" :[,", prev):
			quote = r
		case r == '#' && prev == ' ':
			return strings.TrimSpace(s[:i])
		}
		prev = r
	}
	return strings.TrimSpace(s)
}

func unquote(s string) (string, bool) {
	if s == "" {
		return "", true
	}
	c := s[0]
	if c == '"' || c == '\'' {
		end := len(s) - 1
		if end < 1 || s[end] != c {
			return "", false
		}
		return s[1:end], true
	}
	return s, true
}

func parseFlow(rest string) ([]string, bool) {
	if !strings.HasSuffix(rest, "]") {
		return nil, false
	}
	end := len(rest) - 1
	inner := rest[1:end]
	items := []string{}
	for _, part := range strings.Split(inner, ",") {
		item, ok := unquote(strings.TrimSpace(part))
		if !ok {
			return nil, false
		}
		if item != "" {
			items = append(items, item)
		}
	}
	return items, true
}

func parseYAML(data []byte) ([]yamlEntry, error) {
	if len(data) > MaxPolicyBytes {
		return nil, newError(CodeTooLarge, "policy exceeds %d bytes", MaxPolicyBytes)
	}
	if !utf8.Valid(data) {
		return nil, newError(CodeInvalidYAML, "policy is not valid UTF-8")
	}
	var entries []yamlEntry
	seen := map[string]bool{}
	cur := -1
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	for i, raw := range strings.Split(text, "\n") {
		n := i + 1
		left := strings.TrimLeft(raw, " ")
		if strings.HasPrefix(left, "\t") {
			return nil, newError(CodeInvalidYAML, "line %d: tabs are not allowed for indentation", n)
		}
		indent := len(raw) - len(left)
		line := stripComment(left)
		if line == "" {
			continue
		}
		if line == "-" || strings.HasPrefix(line, "- ") {
			if cur < 0 {
				return nil, newError(CodeInvalidYAML, "line %d: list item without a list key", n)
			}
			item, ok := unquote(strings.TrimSpace(line[1:]))
			if !ok {
				return nil, newError(CodeInvalidYAML, "line %d: unterminated quote", n)
			}
			if item == "" {
				continue
			}
			if len(entries[cur].items) >= MaxListItems {
				return nil, newError(CodeTooLarge, "line %d: more than %d list items", n, MaxListItems)
			}
			entries[cur].items = append(entries[cur].items, item)
			continue
		}
		if indent > 0 {
			return nil, newError(CodeInvalidYAML, "line %d: nested mappings are not supported", n)
		}
		idx := strings.IndexByte(line, ':')
		if idx <= 0 || !yamlKey.MatchString(line[:idx]) {
			return nil, newError(CodeInvalidYAML, "line %d: expected key: value", n)
		}
		key := line[:idx]
		if seen[key] {
			return nil, newError(CodeInvalidYAML, "line %d: duplicate key %s", n, clip(key, 40))
		}
		seen[key] = true
		rest := strings.TrimSpace(line[idx+1:])
		e := yamlEntry{key: key}
		cur = -1
		switch {
		case rest == "":
			e.isList = true
			entries = append(entries, e)
			cur = len(entries) - 1
			continue
		case strings.HasPrefix(rest, "["):
			items, ok := parseFlow(rest)
			if !ok {
				return nil, newError(CodeInvalidYAML, "line %d: malformed inline list", n)
			}
			if len(items) > MaxListItems {
				return nil, newError(CodeTooLarge, "line %d: more than %d list items", n, MaxListItems)
			}
			e.isList = true
			e.items = items
		default:
			v, ok := unquote(rest)
			if !ok {
				return nil, newError(CodeInvalidYAML, "line %d: unterminated quote", n)
			}
			e.scalar = v
		}
		entries = append(entries, e)
	}
	return entries, nil
}

func withDefaults(p Policy) Policy {
	if strings.TrimSpace(p.Team) == "" {
		p.Team = "the team"
	}
	if p.Size == "" {
		p.Size = "small"
	}
	if p.Risk == "" {
		p.Risk = "medium"
	}
	if p.Version == "" {
		p.Version = "0.1"
	}
	return p
}

// ParsePolicy parses a policy in the supported YAML subset: top-level scalars,
// block lists and inline lists. Nested mappings are rejected. Input is limited
// to MaxPolicyBytes and lists to MaxListItems items.
func ParsePolicy(data []byte) (Policy, error) {
	entries, err := parseYAML(data)
	if err != nil {
		return Policy{}, err
	}
	p := Policy{}
	for _, e := range entries {
		switch e.key {
		case "team", "size", "risk", "owner", "review_date", "version":
			if e.isList && len(e.items) > 0 {
				return Policy{}, newError(CodeInvalidPolicy, "key %s must be a scalar", clip(e.key, 40))
			}
			switch e.key {
			case "team":
				p.Team = e.scalar
			case "size":
				p.Size = strings.ToLower(e.scalar)
			case "risk":
				p.Risk = strings.ToLower(e.scalar)
			case "owner":
				p.Owner = e.scalar
			case "review_date":
				p.ReviewDate = e.scalar
			default:
				p.Version = e.scalar
			}
		case "tools", "prohibited_data", "exceptions":
			if !e.isList {
				return Policy{}, newError(CodeInvalidPolicy, "key %s must be a list", clip(e.key, 40))
			}
			switch e.key {
			case "tools":
				p.Tools = e.items
			case "prohibited_data":
				p.ProhibitedData = e.items
			default:
				p.Exceptions = e.items
			}
		}
	}
	p = withDefaults(p)
	switch p.Size {
	case "small", "medium", "large":
	default:
		return Policy{}, newError(CodeInvalidPolicy, "size must be small, medium or large, got %s", clip(p.Size, 40))
	}
	switch p.Risk {
	case "low", "medium", "high":
	default:
		return Policy{}, newError(CodeInvalidPolicy, "risk must be low, medium or high, got %s", clip(p.Risk, 40))
	}
	if p.ReviewDate != "" {
		if _, perr := time.Parse("2006-01-02", p.ReviewDate); perr != nil {
			return Policy{}, newError(CodeInvalidPolicy, "review_date must be YYYY-MM-DD, got %s", clip(p.ReviewDate, 40))
		}
	}
	return p, nil
}
