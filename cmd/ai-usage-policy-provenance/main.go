// Command ai-usage-policy-provenance is the long name of the aipolicy command.
package main

import (
	"os"

	aipp "github.com/Trysac/sk058-ai-usage-policy-provenance"
)

func main() {
	os.Exit(aipp.Run(os.Args[1:], os.Stdout, os.Stderr))
}
