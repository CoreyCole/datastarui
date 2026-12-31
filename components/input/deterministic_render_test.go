package input_test

import (
	"bytes"
	"html"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/coreycole/datastarui/components/form"
	"github.com/coreycole/datastarui/components/input"
	"github.com/coreycole/datastarui/components/textarea"
	"github.com/coreycole/datastarui/utils"
)

func TestAttributeRenderingIsDeterministic(t *testing.T) {
	attrs := templ.Attributes{
		"title":              "Title",
		"data-zeta":          "z",
		"data-alpha":         "a",
		"data-attr:disabled": "$disabled",
		"data-attr:hidden":   "$hidden",
		"data-attr":          `{disabled: $disabled}`,
		"aria-label":         "Field",
		"data-signals":       utils.Signals("field", map[string]any{"z": 1, "a": 2, "m": 3}).DataSignals,
		"data-class":         utils.Signals("field", nil).DataClass(map[string]string{"zeta": "$z", "alpha": "$a", "middle": "$m"}),
	}
	components := map[string]templ.Component{
		"input":    input.Input(input.InputArgs{ID: "field", Attributes: attrs}),
		"textarea": textarea.Textarea(textarea.TextareaArgs{ID: "field", Attributes: attrs}),
		"form":     form.Form(form.FormArgs{ID: "field", Action: "/submit", Attributes: attrs}),
	}
	for name, component := range components {
		t.Run(name, func(t *testing.T) {
			var first []byte
			for i := 0; i < 100; i++ {
				var body bytes.Buffer
				if err := component.Render(t.Context(), &body); err != nil {
					t.Fatal(err)
				}
				if i == 0 {
					first = bytes.Clone(body.Bytes())
					out := html.UnescapeString(body.String())
					previous := -1
					for _, key := range []string{"aria-label", "data-alpha", "data-attr", "data-attr:disabled", "data-attr:hidden", "data-class", "data-signals", "data-zeta", "title"} {
						pos := strings.Index(out, " "+key+"=")
						if pos < 0 || pos <= previous {
							t.Fatalf("attribute %s missing or out of sorted order: %s", key, out)
						}
						previous = pos
					}
					continue
				}
				if !bytes.Equal(first, body.Bytes()) {
					t.Fatalf("render %d differs: first=%s got=%s", i, first, body.String())
				}
			}
		})
	}

	signals := map[string]any{"zeta": true, "alpha": false, "middle": 1}
	const want = `{"field":{"alpha":false,"middle":1,"zeta":true},"formId":"field"}`
	for i := 0; i < 100; i++ {
		if got := form.SignalsWithFormId("field", signals).DataSignals; got != want {
			t.Fatalf("form signals render %d: got %s, want %s", i, got, want)
		}
	}
}
