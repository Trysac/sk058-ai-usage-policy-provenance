// Command aipolicy drafts a team AI usage policy and checks a repository against it.
package main

import (
	"os"

	aipp "github.com/Trysac/sk058-ai-usage-policy-provenance"
)

func main() {
	os.Exit(aipp.Run(os.Args[1:], os.Stdout, os.Stderr))
}
