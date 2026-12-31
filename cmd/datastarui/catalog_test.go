package main

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/coreycole/datastarui/internal/catalog"
)

func runCLI(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var out, errOut bytes.Buffer
	cmd := newRootCommand(context.Background(), &out, &errOut)
	cmd.SetArgs(args)
	err := cmd.Execute()
	return out.String(), err
}

func TestListJSONMatchesCatalog(t *testing.T) {
	out, err := runCLI(t, "list", "--json")
	if err != nil {
		t.Fatal(err)
	}
	var c catalog.Catalog
	if err := json.Unmarshal([]byte(out), &c); err != nil {
		t.Fatalf("list --json: %v\n%s", err, out)
	}
	if len(c.Components) < 20 || c.GoImport != "github.com/coreycole/datastarui/ds" {
		t.Fatalf("unexpected catalog: %d components, import %q", len(c.Components), c.GoImport)
	}
}

func TestShowUnknownComponentFails(t *testing.T) {
	if _, err := runCLI(t, "show", "nope"); err == nil {
		t.Fatal("show nope succeeded")
	}
	out, err := runCLI(t, "show", "button")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "datastarui add button") {
		t.Fatalf("show button = %s", out)
	}
}
