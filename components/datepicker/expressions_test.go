package datepicker

import (
	"html"
	"strings"
	"testing"
)

func TestDatePickerClickOutsideUsesEscapedColonSelector(t *testing.T) {
	for _, mode := range []string{"single", "range"} {
		t.Run(mode, func(t *testing.T) {
			var b strings.Builder
			if err := DatePicker(DatePickerArgs{ID: "picker", Mode: mode}).Render(t.Context(), &b); err != nil {
				t.Fatal(err)
			}
			out := html.UnescapeString(b.String())
			// Two backslashes in the JavaScript string produce one CSS escape.
			want := `button[data-on\\:click*="open"]`
			if !strings.Contains(out, want) {
				t.Errorf("missing escaped colon selector %q: %s", want, out)
			}
			if !strings.Contains(out, "data-on:click=") {
				t.Errorf("missing data-on:click trigger: %s", out)
			}
			if strings.Contains(out, "data-on-click") {
				t.Errorf("rendered legacy data-on-click: %s", out)
			}
		})
	}
}
