# ai-usage-policy-provenance

Drafts a team AI usage policy and a provenance convention for AI-generated code (commit trailers, PR labels, review rules), and checks a repository against it. File-only, no network, no environment reads.

Not legal advice. Regulation last verified: 2026-12-03 (re-check before each delivery). The generated policy is an internal team policy: it claims no legal obligation, certification or conformity, and a human must review it.

## Problem

Teams need a written policy on AI assistant use, and it is often never written. The tool produces a draft that states what is allowed, which data must not be sent to an assistant, how AI-generated code is reviewed, and how it is traced.

## Install

```sh
go install github.com/Trysac/sk058-ai-usage-policy-provenance/cmd/aipolicy@latest
```

The same command is also built as `cmd/ai-usage-policy-provenance`. The free Lite skill in `skill/ai-usage-policy-provenance/` runs with POSIX `sh` and `awk` only, without building anything.

## Use it in an agent

To use it in an agent, copy the folder `skill/ai-usage-policy-provenance/` to where it looks for skills (Claude Code: `~/.claude/skills/`), start a new session and ask for the task ("Write the team AI usage policy.") or call `/ai-usage-policy-provenance`.

## Usage

```sh
printf 'team: Acme\nowner: Jane Doe\n' > ai-policy.yaml
aipolicy draft ai-policy.yaml > docs/ai-policy.md
aipolicy check . --format md
```

In a repository with no policy, `aipolicy check . --format md` prints a report whose first finding is:

```
- `ai-policy.yaml:1` **SK058-R01** no AI usage policy found; expected one of ai-policy.yaml, ai-policy.yml, docs/ai-policy.md, docs/ai-policy.yaml
```

Commands: `draft <file> [--format md|json]`, `check <dir> [--format json|md]`, `rules`. Details in `docs/usage.md`; rule explanations in `docs/rules.md`.

## Exit codes

| Code | Meaning |
|---|---|
| 0 | no findings |
| 1 | findings reported |
| 2 | usage error (bad flag, missing file, invalid YAML) |

## Rules

SK058-R01 no policy, R02 no prohibited data list, R03 no human review rule, R04 no provenance convention, R05 PR template without AI usage field, R06 no owner, R07 no valid review date.

Checks are heuristic keyword checks. A human must review the policy content.

## Why not u078-docs-standard-check

u078-docs-standard-check verifies that required documentation files exist, but not their content. This tool checks the content of an AI usage policy and its provenance rules.

## Security

See [docs/SECURITY.md](docs/SECURITY.md) for the threat model and its limits.

## License

MIT.
