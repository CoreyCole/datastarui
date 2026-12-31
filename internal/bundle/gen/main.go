// Command gen refreshes the embedded copy-in snapshot in internal/bundle/src.
// Run it from the repository root: go generate ./internal/bundle
package main

import (
	"fmt"
	"os"

	"github.com/coreycole/datastarui/internal/bundle"
)

func main() {
	root, err := os.Getwd()
	if err != nil {
		fail(err)
	}
	if err := bundle.SyncSnapshot(root); err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
