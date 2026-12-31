package form

import (
	"regexp"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

var attributePattern = regexp.MustCompile(`[^\s=<>]+(?:="[^"]*")?`)

func renderFormAttributes(t *testing.T, args FormArgs) (map[string]string, string) {
	t.Helper()
	var b strings.Builder
	if err := Form(args).Render(t.Context(), &b); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	start := strings.Index(out, "<form")
	if start < 0 {
		t.Fatalf("no form rendered: %s", out)
	}
	end := strings.Index(out[start:], ">")
	if end < 0 {
		t.Fatalf("unterminated form tag: %s", out)
	}
	attrs := map[string]string{}
	for _, attr := range attributePattern.FindAllString(out[start+len("<form"):start+end], -1) {
		name, value, _ := strings.Cut(attr, "=")
		attrs[name] = strings.Trim(value, "\"")
	}
	return attrs, out
}

func TestFormRendersColonSyntaxAndPreventsSubmit(t *testing.T) {
	tests := []struct {
		name        string
		args        FormArgs
		wantHandler string
	}{
		{
			name:        "default form",
			args:        FormArgs{ID: "login", Action: "/submit"},
			wantHandler: "contentType:",
		},
		{
			name:        "json form",
			args:        FormArgs{ID: "login", Action: "/submit", ContentType: "json"},
			wantHandler: "json",
		},
		{
			name:        "form data fields",
			args:        FormArgs{ID: "login", Action: "/submit", FormDataFields: []string{"login.email"}},
			wantHandler: "filterSignals:",
		},
		{
			name:        "target attribute",
			args:        FormArgs{ID: "login", Action: "/submit", Attributes: templ.Attributes{"data-target": "#errors"}},
			wantHandler: "#errors",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			attrs, out := renderFormAttributes(t, tt.args)
			handler, ok := attrs["data-on:submit__prevent"]
			if !ok {
				t.Fatalf("missing data-on:submit__prevent: %s", out)
			}
			if !strings.Contains(handler, "@post(") || !strings.Contains(handler, "/submit") || !strings.Contains(handler, tt.wantHandler) {
				t.Errorf("unexpected submit handler %q", handler)
			}
			if _, ok := attrs["data-indicator:fetching"]; !ok {
				t.Errorf("missing data-indicator:fetching: %s", out)
			}
			for _, unwanted := range []string{"data-on:submit", "data-on-submit", "data-on-submit__prevent", "data-indicator-fetching"} {
				if _, ok := attrs[unwanted]; ok {
					t.Errorf("unexpected %q: %s", unwanted, out)
				}
			}
		})
	}
}

func TestFormWithoutActionDoesNotRenderSubmitHandler(t *testing.T) {
	attrs, out := renderFormAttributes(t, FormArgs{ID: "plain"})
	for name := range attrs {
		if strings.HasPrefix(name, "data-on") || strings.HasPrefix(name, "data-indicator") {
			t.Fatalf("form without action rendered %q: %s", name, out)
		}
	}
}
