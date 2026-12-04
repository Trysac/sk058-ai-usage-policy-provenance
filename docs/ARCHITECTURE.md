# Architecture

## Purpose

`github.com/Trysac/sk058-ai-usage-policy-provenance` is a small, dependency-free Go module. It drafts a team AI usage policy and a provenance convention for AI-generated code (commit trailers, PR labels, review rules), and checks a repository against them. It is file-only and makes no network calls.

## Shape

```text
caller code --> package aiusagepolicyprovenance (repository root)
                    |
                    +-- pure functions, no I/O, no global mutable state
                    +-- internal/ (optional private helpers)
```

- **Public API**: every exported identifier of the root package. Unexported identifiers and `internal/` packages may change without a major version.
- **Errors**: invalid input returns an error. Exported sentinel errors (such as `ErrBlank`) let callers branch with `errors.Is`. The library does not panic on input, print or exit.
- **Command line**: `cmd/aipolicy` and `cmd/ai-usage-policy-provenance` are entry points over the same logic. They read files, write to standard output and set exit codes 0, 1 or 2.
- **Side effects**: none in the library. Any feature that needs I/O takes an interface (`io.Reader` or a small custom one) instead of opening resources, and the choice is recorded in an ADR.

## Quality contract

The gates are run locally. The repository has no GitHub Actions workflow. See [TESTING.md](TESTING.md).

## Decisions

Architecture decisions are recorded in [decisions/](decisions/) as numbered ADRs.
