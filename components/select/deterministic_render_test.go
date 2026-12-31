package selectcomponent

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/coreycole/datastarui/utils"
)

func TestSelectRenderingIsDeterministic(t *testing.T) {
	args := SelectArgs{
		ID: "theme",
		Options: []SelectOptionArgs{
			{Value: "light1", Label: "Light One", Group: "Light Themes"},
			{Value: "dark1", Label: "Dark One", Group: "Dark Themes"},
			{Value: "plain", Label: "Plain Option"},
			{Value: "zebra1", Label: "Zebra One", Group: "Zebra Themes"},
			{Value: "light2", Label: "Light Two", Group: "Light Themes"},
			{Value: "blue1", Label: "Blue One", Group: "Blue Themes"},
			{Value: "dark2", Label: "Dark Two", Group: "Dark Themes"},
			{Value: "amber1", Label: "Amber One", Group: "Amber Themes"},
			{Value: "gray1", Label: "Gray One", Group: "Gray Themes"},
		},
		Attributes: templ.Attributes{
			"title":              "Theme",
			"aria-label":         "Choose theme",
			"data-attr:disabled": "$locked",
			"data-attr:hidden":   "$hidden",
			"data-zeta":          "z",
			"data-alpha":         "a",
			"data-class": utils.NewDataClass().
				Add("opacity-50", "$disabled").
				Add("hidden", "$hidden").
				Add("border", "$active").
				Build(),
		},
	}
	ordered := []string{
		"Plain Option",
		"Light Themes", "Light One", "Light Two",
		"Dark Themes", "Dark One", "Dark Two",
		"Zebra Themes", "Zebra One",
		"Blue Themes", "Blue One",
		"Amber Themes", "Amber One",
		"Gray Themes", "Gray One",
	}
	var first []byte
	for i := 0; i < 100; i++ {
		var body bytes.Buffer
		if err := Select(args).Render(t.Context(), &body); err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			first = bytes.Clone(body.Bytes())
			rest := body.String()
			for _, text := range ordered {
				pos := strings.Index(rest, text)
				if pos < 0 {
					t.Fatalf("expected %q in input order after previous content:\n%s", text, body.String())
				}
				rest = rest[pos+len(text):]
			}
			values := []string{"plain", "light1", "light2", "dark1", "dark2", "zebra1", "blue1", "amber1", "gray1"}
			for index, value := range values {
				start := strings.Index(body.String(), fmt.Sprintf("data-value=%q", value))
				if start < 0 {
					t.Fatalf("missing option %s", value)
				}
				end := strings.Index(body.String()[start:], ">")
				want := fmt.Sprintf("data-index=%q", fmt.Sprint(index))
				if !strings.Contains(body.String()[start:start+end], want) {
					t.Errorf("option %s: expected %s", value, want)
				}
			}
			continue
		}
		if !bytes.Equal(first, body.Bytes()) {
			t.Fatalf("render %d differs:\nfirst:\n%s\ngot:\n%s", i, first, body.String())
		}
	}
}
