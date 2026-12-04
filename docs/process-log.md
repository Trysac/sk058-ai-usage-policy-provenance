# Process log: sk058

Written by the factory from its own ledger.

## Time

- First event: 2026-12-03T16:43:37+00:00
- Last event: 2026-12-04T00:00:53+00:00
- Elapsed: 437.3 min
- Model time: 948.4 s

## Tokens

- Calls: 10
- input_tokens: 36305
- output_tokens: 357387
- cache_read: 514735
- cache_write_5m: 68518
- cache_write_1h: 55519
- Cost: USD 2.1281
- Models: claude-haiku-5-5, claude-sonnet-5-5

| Phase | Calls | Input | Output | USD |
|---|---|---|---|---|
| generation | 3 | 15877 | 330032 | 1.6668 |
| fix-1 | 2 | 22 | 3051 | 0.1121 |
| audit | 2 | 18 | 6587 | 0.2412 |
| fix-2 | 1 | 14 | 4467 | 0.1013 |
| docs | 2 | 20374 | 13250 | 0.0066 |

## Errors, causes and fixes

- 2026-12-03T16:43:37+00:00 - -> approved: created
- 2026-12-03T16:43:48+00:00 approved -> estimated: expected $0.44 (estimate), worst $0.62
- 2026-12-03T16:43:52+00:00 estimated -> submitted
- 2026-12-03T17:01:57+00:00 submitted -> results_ready
- 2026-12-03T17:01:58+00:00 results_ready -> reconciling
- 2026-12-03T17:01:58+00:00 reconciling -> approved: max_tokens: requeued with effort medium
- 2026-12-03T17:01:58+00:00 approved -> estimated: expected $0.44 (estimate), worst $0.62
- 2026-12-03T17:01:59+00:00 estimated -> submitted
- 2026-12-03T17:16:03+00:00 submitted -> results_ready
- 2026-12-03T17:34:08+00:00 results_ready -> reconciling
- 2026-12-03T17:34:10+00:00 reconciling -> testing
- 2026-12-03T17:35:40+00:00 testing -> fixing: round 1
- 2026-12-03T17:35:55+00:00 fixing -> testing: I added `acceptance_literals_test.go`, which uses each flagged acceptance literal verbatim, but I haven't run the gates, so I don't know yet whether they now pass.

- **Public files:** the test reads `docs/usage.md`, `docs/rules.md` and `skill/ai-usage-policy-provenance/SKILL.md`. It checks that the
- 2026-12-03T17:37:54+00:00 testing -> fixing: round 2
- 2026-12-03T17:38:28+00:00 fixing -> testing: I fixed the three Lite `check.sh` rules and added a Go test for the script. I haven't run the gates or the new test.

- **R06:** it now rejects owner values that start with tbd, todo, n/a, none or "to be", so `Policy owner: TBD (assign before publishing)` reports R06.
- **R05:** it uses the same AI-
- 2026-12-03T17:41:24+00:00 testing -> ready: all gates passed
- 2026-12-03T17:41:25+00:00 ready -> pr_open
- 2026-12-03T18:09:24+00:00 pr_open -> fixing: held from outbox publish: audit left open major logic findings; not published, retried at the end of the run with the findings
- 2026-12-03T18:09:24+00:00 fixing -> failed: audit left open major logic findings; not published, retried at the end of the run with the findings
- 2026-12-03T20:19:47+00:00 failed -> failed: spec notes: last failure and open findings appended for the re-queue
- 2026-12-03T20:19:47+00:00 failed -> approved: retry requested by human
- 2026-12-03T23:26:31+00:00 approved -> estimated: expected $0.44 (estimate), worst $0.62
- 2026-12-03T23:26:54+00:00 estimated -> submitted
- 2026-12-03T23:42:58+00:00 submitted -> results_ready
- 2026-12-03T23:42:58+00:00 results_ready -> reconciling
- 2026-12-03T23:42:59+00:00 reconciling -> testing
- 2026-12-03T23:43:36+00:00 testing -> fixing: round 1
- 2026-12-03T23:54:22+00:00 fixing -> testing: I added `literals_test.go`, which uses each acceptance literal the gate listed, and the gates now pass.

- **Docs and format:** one test checks that `docs/usage.md` and `docs/rules.md` exist and aren't empty, and runs `rules --format md`.
- **Skill and pro paths:** the other test checks that the Lit
- 2026-12-04T00:00:53+00:00 testing -> ready: all gates passed
- 2026-12-04T00:00:53+00:00 ready -> pr_open
- Last error: open audit findings (major): audit left open major logic findings; not published, retried at the end of the run with the findings

## Decisions

- 0001-record-architecture-decisions.md: 1. Record architecture decisions
- 0002-standard-library-only-cli-with-a-keyword-heuristic-checker-a.md: Standard-library-only CLI with a keyword-heuristic checker and a parity-tested Lite script

## Verification

- Fix rounds: 1
- Attempts: 1
- State at writing: pr_open

## Hand fix

- Cause: held for open major audit findings of an earlier generation (Lite R06 accepted a TBD owner, Lite R05 lacked the word boundary and scanned the whole tree, Lite R07 did not validate the date). The regenerated Lite script already uses owner.awk and review.awk, the same six template paths as the CLI and the same regex; a parity test (script_test.go) runs the script against the CLI for every rule case.
- Fix: verified the findings against the final code, dropped GitHub Actions, regenerated this log. No source change was needed.
- Minutes: about 15.
