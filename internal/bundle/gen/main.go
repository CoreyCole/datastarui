// Command gen refreshes the embedded copy-in snapshot in internal/bundle/_src.
// Run it from the repository root: go generate ./internal/bundle
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/coreycole/datastarui/internal/bundle"
)

func main() {
	root, err := repoRoot()
	if err != nil {
		fail(err)
	}
	if err := bundle.SyncSnapshot(root); err != nil {
		fail(err)
	}
}

func repoRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("go.mod not found")
		}
		dir = parent
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
