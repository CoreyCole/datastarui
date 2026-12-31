package bundle

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// SnapshotDir is the committed snapshot directory, relative to the repo root.
const SnapshotDir = "internal/bundle/_src"

// snapshotRoots are the repo paths the copy-in CLI may read.
var snapshotRoots = []string{"components", "utils", "tailwind", "static/css/theme.css", "catalog.json"}

// snapshotFile reports whether a repo-relative file belongs in the snapshot.
func snapshotFile(rel string) bool {
	base := path.Base(rel)
	if strings.HasSuffix(base, "_test.go") || strings.HasSuffix(base, "_templ.go") {
		return false
	}
	switch path.Ext(base) {
	case ".go", ".templ", ".md", ".css", ".js", ".json":
		return true
	}
	return false
}

// SourceFiles lists the repo-relative files that belong in the snapshot.
func SourceFiles(root string) ([]string, error) {
	var out []string
	for _, top := range snapshotRoots {
		abs := filepath.Join(root, filepath.FromSlash(top))
		info, err := os.Stat(abs)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			out = append(out, top)
			continue
		}
		err = filepath.WalkDir(abs, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			rel, err := filepath.Rel(root, p)
			if err != nil {
				return err
			}
			rel = filepath.ToSlash(rel)
			if snapshotFile(rel) {
				out = append(out, rel)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	sort.Strings(out)
	return out, nil
}

// SyncSnapshot rewrites the snapshot under root from the live source tree.
func SyncSnapshot(root string) error {
	files, err := SourceFiles(root)
	if err != nil {
		return err
	}
	dst := filepath.Join(root, filepath.FromSlash(SnapshotDir))
	if err := os.RemoveAll(dst); err != nil {
		return err
	}
	for _, rel := range files {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			return err
		}
		out := filepath.Join(dst, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(out, data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// SnapshotDrift compares the committed snapshot with the live source tree and
// returns a description of every difference. An empty result means fresh.
func SnapshotDrift(root string) ([]string, error) {
	files, err := SourceFiles(root)
	if err != nil {
		return nil, err
	}
	want := map[string]bool{}
	var drift []string
	for _, rel := range files {
		want[rel] = true
		live, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			return nil, err
		}
		snap, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(SnapshotDir), filepath.FromSlash(rel)))
		if err != nil {
			drift = append(drift, "missing from snapshot: "+rel)
			continue
		}
		if !bytes.Equal(live, snap) {
			drift = append(drift, "stale in snapshot: "+rel)
		}
	}
	snapRoot := filepath.Join(root, filepath.FromSlash(SnapshotDir))
	err = filepath.WalkDir(snapRoot, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(snapRoot, p)
		if err != nil {
			return err
		}
		if rel = filepath.ToSlash(rel); !want[rel] {
			drift = append(drift, "extra in snapshot: "+rel)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(drift)
	return drift, nil
}

// Embedded returns the embedded snapshot rooted like the repository
// (components/..., utils/..., catalog.json).
func Embedded() fs.FS {
	sub, err := fs.Sub(FS, "_src")
	if err != nil {
		panic(fmt.Sprintf("bundle: %v", err))
	}
	return sub
}
