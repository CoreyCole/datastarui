package components_test

import (
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/coreycole/datastarui/components/badge"
	"github.com/coreycole/datastarui/components/button"
	"github.com/coreycole/datastarui/components/empty"
	"github.com/coreycole/datastarui/components/form"
	"github.com/coreycole/datastarui/components/input"
	"github.com/coreycole/datastarui/components/list"
	"github.com/coreycole/datastarui/ds"
)

func render(t *testing.T, c templ.Component) string {
	t.Helper()
	var b strings.Builder
	if err := c.Render(context.Background(), &b); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestButtonTypedVariantsAndTouchTarget(t *testing.T) {
	var props button.Props = button.ButtonArgs{Variant: button.VariantOutline, Size: button.SizeSm}
	html := render(t, button.Button(props))
	if !strings.Contains(html, "bg-background") && strings.Contains(html, "border") {
		t.Errorf("outline variant missing: %s", html)
	}
	def := render(t, button.Button(button.ButtonArgs{}))
	if !strings.Contains(def, "min-h-11") || !strings.Contains(def, "md:min-h-9") {
		t.Errorf("default button lacks mobile touch target: %s", def)
	}
	icon := render(t, button.Button(button.ButtonArgs{Size: button.SizeIcon}))
	if !strings.Contains(icon, "size-11") && strings.Contains(icon, "md:size-9") {
		t.Errorf("icon button lacks mobile touch target: %s", icon)
	}
}

func TestInputTouchTarget(t *testing.T) {
	var props input.Props = input.InputArgs{ID: "title"}
	html := render(t, input.Input(props))
	if !strings.Contains(html, "min-h-11") || !strings.Contains(html, "md:min-h-9") {
		t.Errorf("input lacks mobile touch target: %s", html)
	}
}

func TestFormMessageAlwaysRendersMorphTarget(t *testing.T) {
	html := render(t, form.FormMessage(form.FormMessageArgs{ID: "todo-error"}))
	if !strings.Contains(html, `id="todo-error"`) || strings.Contains(html, "hidden") {
		t.Errorf("empty message with ID should render a visible morph target: %s", html)
	}
	html = render(t, form.FormMessage(form.FormMessageArgs{}))
	if !strings.Contains(html, "<p") || !strings.Contains(html, "hidden") {
		t.Errorf("empty message without ID should render hidden: %s", html)
	}
	html = render(t, form.FormMessage(form.FormMessageArgs{ID: "todo-error", Message: "Required"}))
	if !strings.Contains(html, "Required") || strings.Contains(html, "hidden") {
		t.Errorf("message missing: %s", html)
	}
}

func TestBadgeListEmpty(t *testing.T) {
	html := render(t, badge.Badge(badge.Props{Variant: badge.VariantDestructive}))
	if !strings.Contains(html, "bg-destructive") {
		t.Errorf("badge variant: %s", html)
	}
	item := render(t, list.Item(list.ItemProps{Attributes: ds.Morph("todo-1")}))
	if !strings.Contains(item, `<li`) || !strings.Contains(item, `id="todo-1"`) {
		t.Errorf("list item: %s", item)
	}
	ul := render(t, list.List(list.Props{Attributes: ds.Morph("todo-list")}))
	if !strings.HasPrefix(ul, "<ul") || !strings.Contains(ul, `id="todo-list"`) {
		t.Errorf("list: %s", ul)
	}
	ol := render(t, list.List(list.Props{Ordered: true}))
	if !strings.HasPrefix(ol, "<ol") {
		t.Errorf("ordered list: %s", ol)
	}
	e := render(t, empty.Empty(empty.Props{Title: "No todos", Description: "Add one above."}))
	if !strings.Contains(e, "No todos") || !strings.Contains(e, "Add one above.") {
		t.Errorf("empty: %s", e)
	}
}
