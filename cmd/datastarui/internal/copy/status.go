package copy

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Diff reports how copied files differ from datastarui.lock.json. Customized
// files are expected under the copy-in model, so they are reported, not an
// error, unless Options.Strict is set. With Options.Patch it also returns a
// unified diff from the current upstream rendering to the local file.
func Diff(_ context.Context, o Options) (Result, error) {
	p, err := resolve(o)
	if err != nil {
		return Result{}, err
	}
	lock, lockPath, err := readLock(p.target)
	if err != nil {
		return Result{}, err
	}
	want := map[string]bool{}
	for _, name := range o.Components {
		want[name] = true
	}
	owner := map[string]string{}
	for name, c := range lock.Components {
		for _, f := range c.Files {
			owner[f] = name
		}
	}
	var drift []DriftEntry
	var patches []string
	for rel, locked := range lock.Files {
		if len(want) > 0 && !want[owner[rel]] {
			continue
		}
		state, err := fileState(p.target, rel, locked.Hash)
		if err != nil {
			return Result{}, err
		}
		if state == "clean" {
			continue
		}
		drift = append(drift, DriftEntry{Path: rel, Status: state})
		if o.Patch {
			upstream, err := renderSource(p, locked.SourcePath)
			if err != nil {
				return Result{}, err
			}
			local, _ := os.ReadFile(filepath.Join(p.target, filepath.FromSlash(rel)))
			patches = append(patches, unifiedDiff("upstream/"+rel, "local/"+rel, string(upstream), string(local)))
		}
	}
	if len(want) == 0 {
		unmanaged, err := unmanagedFiles(p.target, lock)
		if err != nil {
			return Result{}, err
		}
		drift = append(drift, unmanaged...)
	}
	sortDrift(drift)
	sort.Strings(patches)
	return Result{LockPath: lockPath, TargetRoot: p.target, ImportPath: p.importPath, Drift: drift, Patch: strings.Join(patches, "")}, nil
}

// Doctor checks copied-source health: every locked file is present, copied
// files do not still import DatastarUI component packages, and the app's
// static/input.css imports the copied theme.css. Local customization is
// reported by Diff and only fails doctor with Options.Strict.
func Doctor(ctx context.Context, o Options) error {
	p, err := resolve(o)
	if err != nil {
		return err
	}
	lock, _, err := readLock(p.target)
	if err != nil {
		return err
	}
	var problems []string
	customized := 0
	for rel, locked := range lock.Files {
		state, err := fileState(p.target, rel, locked.Hash)
		if err != nil {
			return err
		}
		switch state {
		case "missing":
			problems = append(problems, "missing "+rel)
		case "customized":
			customized++
		}
		if state == "missing" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(p.target, filepath.FromSlash(rel)))
		if err != nil {
			return err
		}
		text := string(data)
		if strings.Contains(text, upstreamModule+"/components/") || strings.Contains(text, upstreamModule+"/utils") {
			problems = append(problems, rel+" still imports "+upstreamModule+" component packages")
		}
	}
	for _, note := range themeNote(p) {
		problems = append(problems, "static/input.css does not import the copied theme; "+note)
	}
	if o.Strict && customized > 0 {
		problems = append(problems, fmt.Sprintf("%d customized files (--strict)", customized))
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return errors.New("datastarui doctor:\n  " + strings.Join(problems, "\n  "))
	}
	return nil
}

func unmanagedFiles(targetRoot string, lock LockFile) ([]DriftEntry, error) {
	locked := map[string]bool{lockName: true, "AGENTS.md": true}
	for rel := range lock.Files {
		locked[filepath.ToSlash(rel)] = true
	}
	var drift []DriftEntry
	err := filepath.WalkDir(targetRoot, func(p string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(targetRoot, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if locked[rel] || isGeneratedTempl(rel) {
			return nil
		}
		drift = append(drift, DriftEntry{Path: rel, Status: "unmanaged"})
		return nil
	})
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	return drift, err
}

func isGeneratedTempl(p string) bool {
	return strings.HasSuffix(p, "_templ.go")
}

func sortDrift(drift []DriftEntry) {
	sort.Slice(drift, func(i, j int) bool {
		if drift[i].Path == drift[j].Path {
			return drift[i].Status < drift[j].Status
		}
		return drift[i].Path < drift[j].Path
	})
}

// unifiedDiff returns a unified diff of a and b using a longest common
// subsequence over lines. Files here are small component sources.
func unifiedDiff(aName, bName, a, b string) string {
	if a == b {
		return ""
	}
	al := splitLines(a)
	bl := splitLines(b)
	n, m := len(al), len(bl)
	lcs := make([][]int, n+1)
	for i := range lcs {
		lcs[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if al[i] == bl[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else if lcs[i+1][j] >= lcs[i][j+1] {
				lcs[i][j] = lcs[i+1][j]
			} else {
				lcs[i][j] = lcs[i][j+1]
			}
		}
	}
	var body strings.Builder
	i, j := 0, 0
	for i < n && j < m {
		switch {
		case al[i] == bl[j]:
			body.WriteString(" " + al[i] + "\n")
			i++
			j++
		case lcs[i+1][j] >= lcs[i][j+1]:
			body.WriteString("-" + al[i] + "\n")
			i++
		default:
			body.WriteString("+" + bl[j] + "\n")
			j++
		}
	}
	for ; i < n; i++ {
		body.WriteString("-" + al[i] + "\n")
	}
	for ; j < m; j++ {
		body.WriteString("+" + bl[j] + "\n")
	}
	return fmt.Sprintf("--- %s\n+++ %s\n@@ -1,%d +1,%d @@\n%s", aName, bName, n, m, body.String())
}

func splitLines(s string) []string {
	if s == "" {
		return nil
	}
	s = strings.TrimSuffix(s, "\n")
	return strings.Split(s, "\n")
}
