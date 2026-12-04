# Standard-library-only CLI with a keyword-heuristic checker and a parity-tested Lite script

Status: accepted (generated, pending human review)

## Context

The skill must draft a team AI usage policy and check a repository against seven rules, deterministically, with no network, no environment reads and no dependencies. A free Lite skill must work without building the CLI. An earlier attempt let the Lite shell script drift from the CLI on placeholder owners, the AI-usage-field boundary, the PR template search scope and date validation, and it had no tests.

## Decision

All logic lives in the root package aiusagepolicyprovenance with a thin Run(args, stdout, stderr) entry point called by cmd/aipolicy and cmd/ai-usage-policy-provenance. The policy file is read with a small hand-written YAML-subset parser (flat scalars and lists, size and item limits, typed errors with stable codes) instead of a dependency. Rules are plain keyword and regular-expression checks on text, emitted in rule order so output is stable. The Lite scripts re-implement exactly the same definitions in POSIX sh and awk: the same fixed file candidates, the same placeholder list, the same boundary regex and calendar-date validation. A Go test runs the script on every rule fixture and requires byte-identical output to the CLI, so the two cannot drift again.

## Consequences

No third-party code and deterministic output. The YAML subset rejects nested mappings, so richer policy files need extending the parser. Checks are heuristic: a keyword can satisfy a rule without the content being good, which the docs state. Every change to a rule must be made in the Go code and in the Lite script, and the parity test fails if only one side changes.
