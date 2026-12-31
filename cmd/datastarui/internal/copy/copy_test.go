package copy

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// app makes a bare consumer module and returns its root.
func app(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "go.mod"), "module example.com/app\n\ngo 1.25\n")
	return root
}

func opts(root string, components ...string) Options {
	return Options{WorkDir: root, Components: components}
}

func readLockFile(t *testing.T, root string) LockFile {
	t.Helper()
	var lock LockFile
	if err := json.Unmarshal([]byte(readFile(t, filepath.Join(root, "ui/dsui/datastarui.lock.json"))), &lock); err != nil {
		t.Fatal(err)
	}
	return lock
}

func TestAddWithoutFlagsUsesEmbeddedSourceModuleAndUIDsui(t *testing.T) {
	root := app(t)
	result, err := Add(context.Background(), opts(root, "button"))
	if err != nil {
		t.Fatalf("Add() error = %v", err)
	}
	for _, want := range []string{"button/button.templ", "button/variants.go", "utils/tailwind_merge.go", "theme.css", "tailwind/utilities.css"} {
		if !slices.Contains(result.CopiedFiles, want) {
			t.Errorf("CopiedFiles = %v, want %s", result.CopiedFiles, want)
		}
	}
	variants := readFile(t, filepath.Join(root, "ui/dsui/button/variants.go"))
	if !strings.Contains(variants, "\"example.com/app/ui/dsui/utils\"") || strings.Contains(variants, "github.com/coreycole/datastarui") {
		t.Fatalf("import not rewritten to the target dir:\n%s", variants)
	}
	if result.ImportPath != "example.com/app/ui/dsui" {
		t.Errorf("ImportPath = %q", result.ImportPath)
	}
}

func TestAddFromSubdirectoryFindsModuleRoot(t *testing.T) {
	root := app(t)
	sub := filepath.Join(root, "internal", "app")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	result, err := Add(context.Background(), Options{WorkDir: sub, TargetRoot: filepath.Join(root, "ui", "dsui"), Components: []string{"card"}})
	if err != nil {
		t.Fatalf("Add() error = %v", err)
	}
	if result.ImportPath != "example.com/app/ui/dsui" {
		t.Errorf("ImportPath = %q", result.ImportPath)
	}
}

func TestAddPullsLabelForFormAndRewritesComponentImports(t *testing.T) {
	root := app(t)
	if _, err := Add(context.Background(), opts(root, "form")); err != nil {
		t.Fatalf("Add() error = %v", err)
	}
	form := readFile(t, filepath.Join(root, "ui/dsui/form/form.templ"))
	if !strings.Contains(form, "\"example.com/app/ui/dsui/label\"") {
		t.Fatalf("form label import not rewritten:\n%s", form)
	}
	if _, err := os.Stat(filepath.Join(root, "ui/dsui/label/label.templ")); err != nil {
		t.Fatalf("label dependency not copied: %v", err)
	}
}

func TestCopiedUtilsHasNoThirdPartyImports(t *testing.T) {
	root := app(t)
	if _, err := Add(context.Background(), opts(root, "dialog")); err != nil {
		t.Fatalf("Add() error = %v", err)
	}
	entries, err := os.ReadDir(filepath.Join(root, "ui/dsui/utils"))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Name() == "connect_errors.go" || e.Name() == "device.go" {
			t.Errorf("copied utils contains %s", e.Name())
		}
		src := readFile(t, filepath.Join(root, "ui/dsui/utils", e.Name()))
		for _, bad := range []string{"connectrpc.com", "protobuf", "protovalidate", "labstack", "Oudwins"} {
			if strings.Contains(src, bad) {
				t.Errorf("utils/%s imports %s", e.Name(), bad)
			}
		}
	}
}

func TestSecondAddMergesLockFile(t *testing.T) {
	root := app(t)
	if _, err := Add(context.Background(), opts(root, "button")); err != nil {
		t.Fatal(err)
	}
	if _, err := Add(context.Background(), opts(root, "card")); err != nil {
		t.Fatal(err)
	}
	lock := readLockFile(t, root)
	for _, name := range []string{"button", "card", "utils"} {
		if _, ok := lock.Components[name]; !ok {
			t.Errorf("lock missing %s after second add: %v", name, lock.Components)
		}
	}
	if _, ok := lock.Files["button/button.templ"]; !ok {
		t.Errorf("lock lost button files: %v", lock.Files)
	}
	diff, err := Diff(context.Background(), opts(root))
	if err != nil {
		t.Fatal(err)
	}
	if len(diff.Drift) != 0 {
		t.Errorf("drift after two adds = %v", diff.Drift)
	}
}

func TestCustomizedFileIsReportedNotFailedAndUpdateSkipsIt(t *testing.T) {
	root := app(t)
	if _, err := Add(context.Background(), opts(root, "button")); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(root, "ui/dsui/button/variants.go")
	writeFile(t, p, readFile(t, p)+"\n// local edit\n")

	o := opts(root)
	o.Patch = true
	diff, err := Diff(context.Background(), o)
	if err != nil {
		t.Fatal(err)
	}
	if !hasDrift(diff.Drift, "button/variants.go", "customized") {
		t.Fatalf("drift = %v, want customized variants.go", diff.Drift)
	}
	if !strings.Contains(diff.Patch, "+// local edit") {
		t.Fatalf("patch missing local edit:\n%s", diff.Patch)
	}
	if err := Doctor(context.Background(), opts(root)); err != nil {
		t.Fatalf("Doctor() failed on customization: %v", err)
	}
	strict := opts(root)
	strict.Strict = true
	if err := Doctor(context.Background(), strict); err == nil {
		t.Fatal("Doctor(--strict) passed on customization")
	}

	result, err := Update(context.Background(), opts(root))
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if len(result.SkippedFiles) != 1 || !strings.HasPrefix(result.SkippedFiles[0], "button/variants.go") {
		t.Fatalf("SkippedFiles = %v", result.SkippedFiles)
	}
	if !strings.Contains(readFile(t, p), "// local edit") {
		t.Fatal("update overwrote the customization")
	}
	force := opts(root)
	force.Force = true
	if _, err := Update(context.Background(), force); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(readFile(t, p), "// local edit") {
		t.Fatal("update --force kept the customization")
	}
}

func TestDoctorFailsOnMissingFileAndMissingThemeImport(t *testing.T) {
	root := app(t)
	if _, err := Add(context.Background(), opts(root, "button")); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, "static/input.css"), "@import \"tailwindcss\";\n")
	if err := Doctor(context.Background(), opts(root)); err == nil || !strings.Contains(err.Error(), "theme") {
		t.Fatalf("Doctor() = %v, want missing theme import", err)
	}
	writeFile(t, filepath.Join(root, "static/input.css"), "@import \"tailwindcss\";\n@import \"../ui/dsui/theme.css\";\n")
	if err := Doctor(context.Background(), opts(root)); err != nil {
		t.Fatalf("Doctor() = %v", err)
	}
	if err := os.Remove(filepath.Join(root, "ui/dsui/button/args.go")); err != nil {
		t.Fatal(err)
	}
	if err := Doctor(context.Background(), opts(root)); err == nil || !strings.Contains(err.Error(), "missing button/args.go") {
		t.Fatalf("Doctor() = %v, want missing file", err)
	}
}

func TestDiffReportsUnmanagedFiles(t *testing.T) {
	root := app(t)
	if _, err := Add(context.Background(), opts(root, "button")); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, "ui/dsui/button/local.go"), "package button\n")
	writeFile(t, filepath.Join(root, "ui/dsui/button/button_templ.go"), "package button\n")
	result, err := Diff(context.Background(), opts(root))
	if err != nil {
		t.Fatal(err)
	}
	if !hasDrift(result.Drift, "button/local.go", "unmanaged") || len(result.Drift) != 1 {
		t.Fatalf("drift = %v, want only unmanaged local.go", result.Drift)
	}
}

func TestAddRequiresComponentNames(t *testing.T) {
	root := app(t)
	if _, err := Add(context.Background(), opts(root)); err == nil {
		t.Fatal("Add() with no components succeeded")
	}
}

func TestRewriteImportsLeavesDsAlone(t *testing.T) {
	in := "import (\n\t\"github.com/coreycole/datastarui/ds\"\n\t\"github.com/coreycole/datastarui/components/label\"\n\t\"github.com/coreycole/datastarui/utils\"\n)\n"
	got := rewriteImports(in, "example.com/app/ui/dsui")
	want := "import (\n\t\"github.com/coreycole/datastarui/ds\"\n\t\"example.com/app/ui/dsui/label\"\n\t\"example.com/app/ui/dsui/utils\"\n)\n"
	if got != want {
		t.Fatalf("rewriteImports =\n%s\nwant\n%s", got, want)
	}
}

func TestExplicitTargetControlsImportPath(t *testing.T) {
	root := app(t)
	o := opts(root, "button")
	o.TargetRoot = "./pkg/datastarui"
	result, err := Add(context.Background(), o)
	if err != nil {
		t.Fatal(err)
	}
	if result.ImportPath != "example.com/app/pkg/datastarui" {
		t.Fatalf("ImportPath = %q", result.ImportPath)
	}
	if !strings.Contains(readFile(t, filepath.Join(root, "pkg/datastarui/button/variants.go")), "example.com/app/pkg/datastarui/utils") {
		t.Fatal("explicit target import not rewritten")
	}
}

func writeFile(t *testing.T, path, data string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func hasDrift(entries []DriftEntry, path, status string) bool {
	return slices.ContainsFunc(entries, func(entry DriftEntry) bool {
		return entry.Path == path && entry.Status == status
	})
}
