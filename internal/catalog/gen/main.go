// Command gen writes catalog.json and llms.txt at the repository root.
// Run it from the repository root: go generate ./internal/catalog
package main

import (
	"fmt"
	"os"

	"github.com/coreycole/datastarui/internal/catalog"
)

func main() {
	j, err := catalog.JSON()
	if err != nil {
		fail(err)
	}
	l, err := catalog.LLMS()
	if err != nil {
		fail(err)
	}
	if err := os.WriteFile("catalog.json", j, 0o644); err != nil {
		fail(err)
	}
	if err := os.WriteFile("llms.txt", l, 0o644); err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
