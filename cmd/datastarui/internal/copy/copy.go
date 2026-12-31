// Package copy implements the datastarui copy-in commands: add, update, diff,
// status and doctor.
//
// Layout: a component's source lands at <target>/<component>/, shared helpers
// at <target>/utils/, Tailwind utilities at <target>/tailwind/, and the theme
// at <target>/theme.css. Imports of github.com/coreycole/datastarui/components/x
// and .../utils are rewritten to <module>/<target relative to go.mod>/x and
// .../utils. github.com/coreycole/datastarui/ds is never rewritten: ds stays a
// Go import.
package copy

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/coreycole/datastarui/internal/bundle"
	"github.com/coreycole/datastarui/internal/registry"
)

const (
	upstreamModule = "github.com/coreycole/datastarui"
	lockName       = "datastarui.lock.json"
	defaultTarget  = "ui/dsui"
	legacyTarget   = "pkg/datastarui"
)

// Options configures a copied-source operation. Empty SourceRoot reads the
// source embedded in the CLI. Empty TargetRoot means ./ui/dsui (or an existing
// ./pkg/datastarui copy). Empty TargetModule is read from the nearest go.mod.
// Empty WorkDir means the process working directory.
type Options struct {
	SourceRoot   string
	TargetRoot   string
	TargetModule string
	WorkDir      string
	Components   []string
	Force        bool // overwrite locally customized files
	Strict       bool // diff and doctor fail on customized files
	Patch        bool // diff prints unified diffs
}

// Result describes a copied-source operation result.
type Result struct {
	CopiedFiles  []string
	SkippedFiles []string
	LockPath     string
	TargetRoot   string
	ImportPath   string
	Components   []string
	Drift        []DriftEntry
	Patch        string
	Notes        []string
}

// DriftEntry describes one target file that differs from the lock.
type DriftEntry struct {
	Path   string
	Status string // customized | missing | unmanaged
}

// LockFile records copied-source provenance.
type LockFile struct {
	Source     string                     `json:"source"`
	Commit     string                     `json:"commit"`
	ModulePath string                     `json:"modulePath"`
	TargetDir  string                     `json:"targetDir,omitempty"`
	Components map[string]LockedComponent `json:"components"`
	Files      map[string]LockedFile      `json:"files"`
}

// LockedComponent records copied files for one component.
type LockedComponent struct {
	Version string   `json:"version"`
	Files   []string `json:"files"`
}

// LockedFile records source path and copied hash for one target file.
type LockedFile struct {
	SourcePath string `json:"sourcePath"`
	Hash       string `json:"hash"`
}

// project is a resolved consumer location.
type project struct {
	target     string // absolute target dir
	moduleRoot string
	module     string
	importPath string // Go import path of the target dir
	source     fs.FS
	sourceName string
}

func (o Options) workDir() (string, error) {
	if o.WorkDir != "" {
		return filepath.Abs(o.WorkDir)
	}
	return os.Getwd()
}

func findModule(dir string) (root, module string, err error) {
	for {
		data, readErr := os.ReadFile(filepath.Join(dir, "go.mod"))
		if readErr == nil {
			for _, line := range strings.Split(string(data), "\n") {
				line = strings.TrimSpace(line)
				if strings.HasPrefix(line, "module ") {
					m := strings.TrimSpace(strings.TrimPrefix(line, "module "))
					m = strings.Trim(m, "\"`")
					return dir, m, nil
				}
			}
			return "", "", fmt.Errorf("no module line in %s", filepath.Join(dir, "go.mod"))
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", "", errors.New("no go.mod found in this directory or its parents; run inside the app or pass --module")
		}
		dir = parent
	}
}

func resolve(o Options) (project, error) {
	var p project
	wd, err := o.workDir()
	if err != nil {
		return p, err
	}
	target := o.TargetRoot
	if target == "" {
		target = defaultTarget
		if _, err := os.Stat(filepath.Join(wd, legacyTarget, lockName)); err == nil {
			if _, err := os.Stat(filepath.Join(wd, defaultTarget, lockName)); err != nil {
				target = legacyTarget
			}
		}
	}
	if !filepath.IsAbs(target) {
		target = filepath.Join(wd, target)
	}
	p.target = filepath.Clean(target)

	root, module, modErr := findModule(p.target)
	if modErr != nil {
		root, module, modErr = findModule(wd)
	}
	if o.TargetModule != "" {
		module = o.TargetModule
	}
	if module == "" {
		return p, modErr
	}
	if modErr != nil || root == "" {
		return p, fmt.Errorf("cannot locate the app's go.mod to compute the import path for %s", p.target)
	}
	rel, err := filepath.Rel(root, p.target)
	if err != nil {
		return p, err
	}
	rel = filepath.ToSlash(rel)
	if rel == ".." || strings.HasPrefix(rel, "../") {
		return p, fmt.Errorf("target %s is outside the module at %s", p.target, root)
	}
	p.moduleRoot, p.module = root, module
	p.importPath = module
	if rel != "." {
		p.importPath += "/" + rel
	}

	if o.SourceRoot != "" {
		abs := o.SourceRoot
		if !filepath.IsAbs(abs) {
			abs = filepath.Join(wd, abs)
		}
		if _, err := os.Stat(filepath.Join(abs, "components")); err != nil {
			return p, fmt.Errorf("--source %s is not a DatastarUI checkout (no components/ directory)", o.SourceRoot)
		}
		p.source = os.DirFS(abs)
		p.sourceName = filepath.Clean(o.SourceRoot)
	} else {
		p.source = bundle.Embedded()
		p.sourceName = "embedded"
	}
	return p, nil
}

// rewriteTargetPath maps a source path to its path inside the target dir.
func rewriteTargetPath(srcRel string) string {
	srcRel = filepath.ToSlash(srcRel)
	switch srcRel {
	case registry.ThemeFile:
		return "theme.css"
	}
	return strings.TrimPrefix(srcRel, "components/")
}

// rewriteImports points DatastarUI component and utils imports at the copy.
func rewriteImports(content, importPath string) string {
	content = strings.ReplaceAll(content, upstreamModule+"/components/", importPath+"/")
	content = strings.ReplaceAll(content, upstreamModule+"/utils", importPath+"/utils")
	return content
}

func renderSource(p project, srcRel string) ([]byte, error) {
	var data []byte
	var err error
	if srcRel == registry.UtilsTwMerge {
		data = []byte(twMergeStub)
	} else {
		data, err = fs.ReadFile(p.source, srcRel)
		if err != nil {
			return nil, err
		}
	}
	switch path.Ext(srcRel) {
	case ".go", ".templ":
		return []byte(rewriteImports(string(data), p.importPath)), nil
	}
	return data, nil
}

func hashBytes(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func hashFile(p string) (string, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func writeLock(targetRoot string, lock LockFile) error {
	data, err := json.MarshalIndent(lock, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if err := os.MkdirAll(targetRoot, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(targetRoot, lockName), data, 0o644)
}

func readLock(targetRoot string) (LockFile, string, error) {
	lockPath := filepath.Join(targetRoot, lockName)
	data, err := os.ReadFile(lockPath)
	if err != nil {
		return LockFile{}, lockPath, err
	}
	var lock LockFile
	if err := json.Unmarshal(data, &lock); err != nil {
		return LockFile{}, lockPath, err
	}
	if lock.Components == nil {
		lock.Components = map[string]LockedComponent{}
	}
	if lock.Files == nil {
		lock.Files = map[string]LockedFile{}
	}
	return lock, lockPath, nil
}

func sourceCommit(ctx context.Context, o Options, p project) string {
	if o.SourceRoot == "" {
		return "embedded"
	}
	c := exec.CommandContext(ctx, "git", "rev-parse", "HEAD")
	c.Dir = o.SourceRoot
	out, err := c.Output()
	if err != nil {
		return "unknown"
	}
	return strings.TrimSpace(string(out))
}

// fileState compares a target file with its locked hash.
func fileState(target, rel, lockedHash string) (string, error) {
	got, err := hashFile(filepath.Join(target, filepath.FromSlash(rel)))
	if errors.Is(err, os.ErrNotExist) {
		return "missing", nil
	}
	if err != nil {
		return "", err
	}
	if got != lockedHash {
		return "customized", nil
	}
	return "clean", nil
}

// planned is one file an add or update wants to write.
type planned struct {
	component string
	srcRel    string
	targetRel string
}

func plan(components []string, update bool, lock LockFile, haveLock bool) ([]planned, []registry.ComponentManifest, error) {
	reg := registry.Default()
	if len(components) == 0 {
		if update && haveLock {
			for name := range lock.Components {
				if _, ok := reg.Components[name]; ok {
					components = append(components, name)
				}
			}
			sort.Strings(components)
		} else if update {
			return nil, nil, fmt.Errorf("nothing installed: no %s in the target", lockName)
		} else {
			return nil, nil, errors.New("name at least one component, for example: datastarui add button input form (see: datastarui list)")
		}
	}
	resolved, err := reg.Resolve(components)
	if err != nil {
		return nil, nil, err
	}
	var files []planned
	for _, m := range resolved {
		for _, src := range m.Files {
			files = append(files, planned{component: m.Name, srcRel: src, targetRel: rewriteTargetPath(src)})
		}
	}
	// Every copy gets the theme tokens and the Tailwind utilities.
	for _, extra := range []planned{
		{component: "theme", srcRel: registry.ThemeFile, targetRel: "theme.css"},
	} {
		files = append(files, extra)
	}
	tw, _ := reg.Resolve([]string{"tailwind"})
	for _, m := range tw {
		for _, src := range m.Files {
			files = append(files, planned{component: "tailwind", srcRel: src, targetRel: rewriteTargetPath(src)})
		}
	}
	return files, resolved, nil
}

func copyComponents(ctx context.Context, o Options, update bool) (Result, error) {
	p, err := resolve(o)
	if err != nil {
		return Result{}, err
	}
	lock, lockPath, lockErr := readLock(p.target)
	haveLock := lockErr == nil
	if lockErr != nil && !errors.Is(lockErr, os.ErrNotExist) {
		return Result{}, lockErr
	}
	if !haveLock {
		if update {
			return Result{}, fmt.Errorf("nothing installed: %s not found (run datastarui add first)", lockPath)
		}
		lock = LockFile{Components: map[string]LockedComponent{}, Files: map[string]LockedFile{}}
	}
	files, resolved, err := plan(o.Components, update, lock, haveLock)
	if err != nil {
		return Result{}, err
	}

	commit := sourceCommit(ctx, o, p)
	lock.Source = p.sourceName
	lock.Commit = commit
	lock.ModulePath = p.module
	if rel, err := filepath.Rel(p.moduleRoot, p.target); err == nil {
		lock.TargetDir = filepath.ToSlash(rel)
	}

	result := Result{LockPath: lockPath, TargetRoot: p.target, ImportPath: p.importPath}
	touched := map[string][]string{}
	for _, f := range files {
		want, err := renderSource(p, f.srcRel)
		if err != nil {
			return Result{}, err
		}
		outPath := filepath.Join(p.target, filepath.FromSlash(f.targetRel))
		locked, isLocked := lock.Files[f.targetRel]
		current, readErr := os.ReadFile(outPath)
		exists := readErr == nil
		if readErr != nil && !errors.Is(readErr, os.ErrNotExist) {
			return Result{}, readErr
		}

		write := true
		switch {
		case !exists:
			// missing or new: write it
		case string(current) == string(want):
			write = false
		case o.Force:
			// overwrite
		case isLocked && hashBytes(current) == locked.Hash:
			// clean copy of an older upstream: refresh it
		case !isLocked && !update:
			// add never clobbers a file it does not manage
			write = false
			result.SkippedFiles = append(result.SkippedFiles, f.targetRel+" (exists and is not managed; pass --force to overwrite)")
			continue
		default:
			write = false
			result.SkippedFiles = append(result.SkippedFiles, f.targetRel+" (customized locally; run 'datastarui diff --patch' or pass --force)")
			continue
		}
		if write {
			if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
				return Result{}, err
			}
			if err := os.WriteFile(outPath, want, 0o644); err != nil {
				return Result{}, err
			}
			result.CopiedFiles = append(result.CopiedFiles, f.targetRel)
		}
		lock.Files[f.targetRel] = LockedFile{SourcePath: f.srcRel, Hash: hashBytes(want)}
		touched[f.component] = append(touched[f.component], f.targetRel)
	}
	for _, m := range resolved {
		result.Components = append(result.Components, m.Name)
	}
	for name, list := range touched {
		prev := lock.Components[name]
		set := map[string]bool{}
		for _, f := range prev.Files {
			set[f] = true
		}
		for _, f := range list {
			set[f] = true
		}
		merged := make([]string, 0, len(set))
		for f := range set {
			merged = append(merged, f)
		}
		sort.Strings(merged)
		lock.Components[name] = LockedComponent{Version: commit, Files: merged}
	}
	if err := writeLock(p.target, lock); err != nil {
		return Result{}, err
	}
	sort.Strings(result.CopiedFiles)
	sort.Strings(result.SkippedFiles)
	result.Notes = append(result.Notes, themeNote(p)...)
	return result, nil
}

// themeNote tells the caller how to load the copied theme when the app's
// Tailwind entry does not import it yet.
func themeNote(p project) []string {
	input := filepath.Join(p.moduleRoot, "static", "input.css")
	data, err := os.ReadFile(input)
	if err != nil {
		return nil
	}
	if strings.Contains(string(data), "theme.css") {
		return nil
	}
	rel, err := filepath.Rel(filepath.Dir(input), filepath.Join(p.target, "theme.css"))
	if err != nil {
		return nil
	}
	return []string{fmt.Sprintf("add to static/input.css: @import \"%s\";", filepath.ToSlash(rel))}
}

// Add copies selected DatastarUI source into a consumer target and merges the
// lock file with components installed earlier.
func Add(ctx context.Context, opts Options) (Result, error) {
	return copyComponents(ctx, opts, false)
}

// Update refreshes installed DatastarUI source. With no component names it
// refreshes everything in the lock. Customized files are skipped unless Force.
func Update(ctx context.Context, opts Options) (Result, error) {
	return copyComponents(ctx, opts, true)
}
