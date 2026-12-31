package registry

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestResolveIncludesDependencies(t *testing.T) {
	t.Parallel()

	manifests, err := Default().Resolve([]string{"select"})
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}

	var names []string
	for _, manifest := range manifests {
		names = append(names, manifest.Name)
	}
	if !slices.Contains(names, "utils") || !slices.Contains(names, "select") {
		t.Fatalf("Resolve(select) names = %v, want utils and select", names)
	}
}

func TestResolveUnknownComponent(t *testing.T) {
	t.Parallel()

	_, err := Default().Resolve([]string{"nope"})
	var unknown UnknownComponentError
	if !errors.As(err, &unknown) {
		t.Fatalf("Resolve(unknown) error = %T %v, want UnknownComponentError", err, err)
	}
}

func TestDefaultRegistryContainsOutlineComponents(t *testing.T) {
	t.Parallel()

	registry := Default()
	for _, name := range []string{"avatar", "breadcrumb", "button", "card", "checkbox", "dialog", "dropdown", "form", "input", "label", "select", "sheet", "tabs", "textarea", "tooltip", "utils", "tailwind"} {
		if _, ok := registry.Components[name]; !ok {
			t.Fatalf("Default registry missing %q", name)
		}
	}
}

func TestComponentManifestIncludesCompletePublicSource(t *testing.T) {
	t.Parallel()

	breadcrumb := Default().Components["breadcrumb"]
	if !slices.Contains(breadcrumb.Files, "components/breadcrumb/fromitems.templ") {
		t.Fatalf("breadcrumb files = %v, want fromitems.templ", breadcrumb.Files)
	}
}

// TestRegistryCoversSourceImports checks that every registered file exists and
// that every DatastarUI package it imports is a declared dependency, so a
// copied component always compiles.
func TestRegistryCoversSourceImports(t *testing.T) {
	reg := Default()
	root := "../bundle/_src"
	for name, m := range reg.Components {
		deps, err := reg.Resolve(append([]string{name}, m.Dependencies...))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		available := map[string]bool{}
		for _, d := range deps {
			available[d.Name] = true
		}
		for _, f := range m.Files {
			data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(f)))
			if err != nil {
				t.Errorf("%s: %v", name, err)
				continue
			}
			if !strings.HasSuffix(f, ".go") && !strings.HasSuffix(f, ".templ") {
				continue
			}
			for _, imp := range imports(string(data)) {
				var dep string
				switch {
				case strings.HasPrefix(imp, "github.com/coreycole/datastarui/components/"):
					dep = strings.TrimPrefix(imp, "github.com/coreycole/datastarui/components/")
				case imp == "github.com/coreycole/datastarui/utils":
					dep = "utils"
				case strings.HasPrefix(imp, "github.com/coreycole/datastarui/ds"):
					continue // ds stays a Go import
				case strings.Contains(strings.Split(imp, "/")[0], ".") && imp != "github.com/a-h/templ":
					t.Errorf("%s: %s imports third-party package %s", name, f, imp)
					continue
				default:
					continue
				}
				if !available[dep] {
					t.Errorf("%s: %s imports %s but %q is not a dependency", name, f, imp, dep)
				}
			}
		}
	}
}

func imports(src string) []string {
	var out []string
	for _, line := range strings.Split(src, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "import ") {
			line = strings.TrimSpace(strings.TrimPrefix(line, "import "))
		}
		if strings.HasPrefix(line, "\"") && strings.HasSuffix(line, "\"") {
			out = append(out, strings.Trim(line, "\""))
		}
	}
	return out
}
