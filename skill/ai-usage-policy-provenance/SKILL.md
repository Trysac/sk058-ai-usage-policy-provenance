---
name: ai-usage-policy-provenance
description: "Draft a team AI usage policy and a provenance convention for AI-generated code (commit trailers, PR labels, review rules), and check a repo against it. File-only, no network. Use when writing a team AI usage policy or deciding how to trace AI-generated code."
metadata:
  version: "1.0.0"
---

# AI usage policy and provenance (Lite)

Not legal advice. Regulation last verified: 2026-12-03 (re-check before each delivery). The result is an internal team policy; it is not a certification and claims no legal obligation. A human must review it.

## When to use

- "Write the team AI usage policy."
- "How do we trace AI-generated code?"
- "What data must not go to an assistant?"
- "Review rule for PRs that used AI."
- A repo has `ai-policy.yaml` or `docs/ai-policy.md`.

## When NOT to use

- Detecting AI-generated code without trailers or labels: the check reads declared provenance and cannot infer authorship.
- Security permissions of the coding agent: use agent-config-audit.
- AI management system evidence for an auditor: use iso42001-evidence-pack.
- Reviewing the quality of generated tests: use ai-test-reviewer.
- Enforcing the policy in CI: the skill drafts rules and checks a repo; wiring it into a pipeline is a separate change.

## Agent flow

1. Ask which tools the team uses, which data classes exist and the risk level.
2. Copy `references/policy-template.md` to `docs/ai-policy.md` and fill it in.
3. Review the sections: permitted uses, prohibited data, human review, traceability.
4. Run `sh scripts/check.sh <repo-dir>` to see whether the repo complies.
5. Add the PR template field and the commit trailer convention.
6. Set exceptions and the policy owner.
7. Save the policy with a version and a review date (YYYY-MM-DD).

## Scripts

`sh scripts/check.sh <dir>` prints findings as `file:line: RULE message` and exits 0 (no findings), 1 (findings) or 2 (usage error). It covers rules SK058-R01 to SK058-R07 with grep, sed and awk only, reads files only and needs no build. The helper files `owner.awk` and `review.awk` must stay next to it.

## References

- `references/checklist.md`: what each rule looks for.
- `references/policy-template.md`: short policy template.

## Limits

The check is a keyword heuristic and cannot judge quality. It does not detect AI-generated code and gives no legal or intellectual-property advice.
