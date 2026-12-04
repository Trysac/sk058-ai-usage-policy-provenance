# Stack

## Used

| Tool | Why |
|---|---|
| Go >= 1.23 | Oldest supported release line; one toolchain covers build, test and format. |
| Standard library only | No third-party dependencies, so there is no dependency supply chain to review. |
| Go modules | Module definition and checksum verification (`go.sum`). |
| go test | Built-in tests and runnable examples. |
| POSIX sh and awk | Used only by the Lite skill scripts, which run without building the CLI. |

## Discarded

| Tool | Why not |
|---|---|
| Third-party Go libraries | The module stays dependency-free; the standard library covers the needed functions. |
| GitHub Actions | No CI workflow; the repository is validated locally. |
