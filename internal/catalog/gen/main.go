// Command gen writes catalog.json and llms.txt at the repository root.
// Run it from the repository root: go generate ./internal/catalog
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/coreycole/datastarui/internal/catalog"
)

func main() {
	root, err := repoRoot()
	if err != nil {
		fail(err)
	}
	j, err := catalog.JSON()
	if err != nil {
		fail(err)
	}
	l, err := catalog.LLMS()
	if err != nil {
		fail(err)
	}
	if err := os.WriteFile(filepath.Join(root, "catalog.json"), j, 0o644); err != nil {
		fail(err)
	}
	if err := os.WriteFile(filepath.Join(root, "llms.txt"), l, 0o644); err != nil {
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
