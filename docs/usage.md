# Usage

Not legal advice. Regulation last verified: 2026-12-03. The tool reads files only: no network, no environment reads, no execution of analysed code.

## Commands

`aipolicy draft <ai-policy.yaml> [--format md|json]` drafts the six-section policy (permitted uses, prohibited data, human review, traceability, exceptions, ownership and review). Default format is `md`. The JSON form has `sections[]` and `findings[]`.

`aipolicy check <dir> [--format json|md]` checks a repository against rules SK058-R01 to SK058-R07. Default format is `json`.

`aipolicy rules [--format json|md]` lists the rules.

`--format=json` and `--format json` are both accepted.

## Policy file

`ai-policy.yaml` is a small YAML subset: top-level scalars (`team`, `size` small|medium|large, `risk` low|medium|high, `owner`, `review_date` as YYYY-MM-DD, `version`), lists (`tools`, `prohibited_data`, `exceptions`) as block lists or inline `[a, b]`. Nested mappings and tabs are rejected. Limits: 64 KiB, 200 items per list.

## Where check looks

Policy: first existing of `ai-policy.yaml`, `ai-policy.yml`, `docs/ai-policy.md`, `docs/ai-policy.yaml`. PR template: `pull_request_template.md`, `PULL_REQUEST_TEMPLATE.md`, the same two under `docs/`, and the same two under `.github/`. Files above 1 MiB are rejected.

## Exit codes

0 no findings, 1 findings, 2 usage error (unknown command or flag, missing file, invalid YAML or values, input over the size limit).

## Errors

Every error has a stable code: usage, not_found, too_large, invalid_yaml, invalid_policy.
