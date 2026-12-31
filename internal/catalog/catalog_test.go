package catalog

import (
	"bytes"
	"os"
	"testing"

	"github.com/coreycole/datastarui/internal/registry"
)

func TestGeneratedFilesAreCurrent(t *testing.T) {
	j, err := JSON()
	if err != nil {
		t.Fatal(err)
	}
	l, err := LLMS()
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string][]byte{"../../catalog.json": j, "../../llms.txt": l} {
		got, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("%s: %v (run go generate ./internal/catalog)", path, err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s is stale; run go generate ./internal/catalog", path)
		}
	}
}

func TestCatalogListsEveryCopyableComponent(t *testing.T) {
	c, err := Build()
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, e := range c.Components {
		got[e.Name] = true
		if e.Description == "" || e.Snippet == "" || len(e.Files) == 0 {
			t.Errorf("%s: incomplete entry %+v", e.Name, e)
		}
	}
	for _, name := range registry.Default().Names() {
		if name == "utils" || name == "tailwind" {
			continue
		}
		if !got[name] {
			t.Errorf("catalog missing %s", name)
		}
	}
}
