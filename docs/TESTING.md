# Testing

## Running

```sh
go test -cover ./...      # unit and end-to-end tests with coverage summary
```

## Policy

- Every rule (SK058-R01 to SK058-R07) has at least one positive fixture case, which must produce the finding, and one negative fixture case, which must not.
- Unit tests cover the library. End-to-end tests run the CLI against fixture repositories.
- Fixtures are written to temporary directories by the tests. They are not committed as build or tool configuration files. Insecure or vulnerable samples are inert data and are never executed.
- Output is byte-identical across repeated runs on the same input. Tests check this.
- The Lite scripts in `skill/ai-usage-policy-provenance/scripts/` are checked for parity with the CLI rules.
- Tests are deterministic: no network, no environment reads, no dependence on test order.

## Layout

`<file>_test.go` sits next to the file it tests. Fixtures are generated in temporary directories during the tests.
