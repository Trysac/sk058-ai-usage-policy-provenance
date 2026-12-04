# Security notes

## Threat model

`github.com/Trysac/sk058-ai-usage-policy-provenance` is a file-only tool with no network access and no environment reads. It does not execute the code it analyses.

Defended:

- **Network access**: the tool makes no network calls.
- **Environment**: the tool does not read environment variables.
- **Code execution**: analysed files are read as text and never executed.
- **Non-determinism**: output is ordered and byte-identical across runs on the same input.
- **Untrusted input**: invalid flags, missing files and invalid YAML produce a usage error (exit code 2) instead of undefined behaviour.
- **Dependencies**: the module uses the standard library only.

Not defended:

- **Detection accuracy**: the checks are heuristic keyword checks. They can miss a policy or report a missing one that exists in another form. A human must review the policy content.
- **Provenance**: the tool does not detect AI-generated code. It checks only that a convention is written down.
- **Legal content**: the generated policy is not legal advice and claims no obligation, certification or conformity.
- **Insecure samples**: fixtures and examples that contain insecure code are inert data, never executed.

## Reporting

To report a vulnerability, open a private report with the repository maintainer.
