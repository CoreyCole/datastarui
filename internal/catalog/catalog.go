// Package catalog builds the machine-readable component catalog and llms.txt
// from the copy-in registry plus short descriptions, so agents can discover
// components with one command: datastarui list --json.
//go:generate go run ./gen

package catalog

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/coreycole/datastarui/internal/registry"
)

// Signals describes a component's signal contract. It stays empty for
// components that own no signals.
type Signals struct {
	Prop    string   `json:"prop,omitempty"`
	Default string   `json:"default,omitempty"`
	Fields  []string `json:"fields,omitempty"`
	Events  []string `json:"events,omitempty"`
}

// Entry is one catalog component.
type Entry struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Files       []string `json:"files"`
	Deps        []string `json:"deps"`
	CSS         []string `json:"css"`
	Signals     Signals  `json:"signals"`
	Snippet     string   `json:"snippet"`
}

// Catalog is the full catalog.
type Catalog struct {
	Install    string  `json:"install"`
	Target     string  `json:"target"`
	GoImport   string  `json:"goImport"`
	Components []Entry `json:"components"`
}

type meta struct {
	description string
	snippet     string
}

var descriptions = map[string]meta{
	"avatar":         {"Initials or image avatar.", "@avatar.Avatar(avatar.AvatarArgs{})"},
	"badge":          {"Small status label with typed variants.", "@badge.Badge(badge.Props{Variant: badge.VariantSecondary}) { Done }"},
	"breadcrumb":     {"Breadcrumb navigation trail.", "@breadcrumb.Breadcrumb(breadcrumb.BreadcrumbArgs{}) { ... }"},
	"button":         {"Button and link button with typed variants and sizes; 44px tall on mobile.", "@button.Button(button.Props{Variant: button.VariantOutline}) { Save }"},
	"calendar":       {"Calendar date grid driven by signals.", "@calendar.Calendar(calendar.CalendarArgs{})"},
	"card":           {"Card container with header, title, content and footer parts.", "@card.Card(card.Props{}) { @card.CardContent(card.CardContentArgs{}) { ... } }"},
	"checkbox":       {"Checkbox bound to a signal.", "@checkbox.Checkbox(checkbox.CheckboxArgs{ID: \"done\"})"},
	"dateinput":      {"Text input for dates.", "@dateinput.DateInput(dateinput.DateInputArgs{})"},
	"datepicker":     {"Date input with a calendar popover.", "@datepicker.DatePicker(datepicker.DatePickerArgs{})"},
	"dialog":         {"Modal dialog.", "@dialog.Dialog(dialog.DialogArgs{ID: \"edit\"}) { ... }"},
	"dropdown":       {"Dropdown menu.", "@dropdown.DropdownMenu(dropdown.DropdownMenuArgs{}) { ... }"},
	"empty":          {"Empty state with title, description and optional action.", "@empty.Empty(empty.Props{Title: \"No todos yet\"})"},
	"form":           {"Form wrapper that submits with colon syntax and __prevent; includes label, item and morphable message parts.", "@form.Form(form.FormArgs{ID: \"todo\", Action: \"./todos\"}) { ... }"},
	"infinitescroll": {"Loads more items when the sentinel scrolls into view.", "@infinitescroll.InfiniteScroll(infinitescroll.InfiniteScrollArgs{})"},
	"input":          {"Text input; 44px tall on mobile.", "@input.Input(input.Props{ID: \"title\", Name: \"title\"})"},
	"joystick":       {"Virtual 2D thumbstick with optional x/y axis lock, pointer capture, keyboard fallback, CustomEvents, and opt-in Datastar signal sync.", "@joystick.Joystick(joystick.Props{Name: \"_move\", Label: \"Move\"})"},
	"label":          {"Form label.", "@label.Label(label.LabelArgs{For: \"title\"}) { Title }"},
	"list":           {"Plain <ul> or <ol> with <li> items and morph attributes.", "@list.List(list.Props{Attributes: ds.Morph(\"todo-list\")}) { ... }"},
	"popover":        {"Anchored popover with trigger and content parts.", "@popover.PopoverContent(popover.PopoverContentArgs{}) { ... }"},
	"select":         {"Custom select listbox.", "@selectcomponent.Select(selectcomponent.SelectArgs{ID: \"pick\"})"},
	"sheet":          {"Side sheet overlay.", "@sheet.Sheet(sheet.SheetArgs{ID: \"menu\"}) { ... }"},
	"sidebar":        {"App sidebar with mobile drawer.", "@sidebar.SidebarDesktop(sidebar.SidebarDesktopArgs{}) { ... }"},
	"tabs":           {"Tab list and panels.", "@tabs.Tabs(tabs.TabsArgs{ID: \"tabs\"}) { ... }"},
	"textarea":       {"Multi-line text input.", "@textarea.Textarea(textarea.TextareaArgs{ID: \"notes\"})"},
	"themetoggle":    {"Light/dark theme toggle button.", "@themetoggle.ThemeToggle(themetoggle.ThemeToggleArgs{})"},
	"toast":          {"Toast notifications.", "@toast.ToastContainer(toast.ToastContainerArgs{})"},
	"tooltip":        {"Hover tooltip with trigger and content parts.", "@tooltip.TooltipContent(tooltip.TooltipContentArgs{}) { ... }"},
}

var componentSignals = map[string]Signals{
	"joystick": {
		Prop:    "Name",
		Default: "_joystick",
		Fields:  []string{"x", "y", "magnitude", "angle", "active"},
		Events:  []string{"dsui:joystick:start", "dsui:joystick:move", "dsui:joystick:end"},
	},
}

// Build returns the catalog for the default registry.
func Build() (Catalog, error) {
	reg := registry.Default()
	c := Catalog{
		Install:  "datastarui add <name>...",
		Target:   "ui/dsui/<name>/",
		GoImport: "github.com/coreycole/datastarui/ds",
	}
	for _, name := range reg.Names() {
		if name == "utils" || name == "tailwind" {
			continue
		}
		m, ok := descriptions[name]
		if !ok {
			return Catalog{}, fmt.Errorf("catalog: no description for component %q", name)
		}
		deps := append([]string{}, reg.Components[name].Dependencies...)
		sort.Strings(deps)
		if deps == nil {
			deps = []string{}
		}
		e := Entry{Name: name, Description: m.description, Snippet: m.snippet, Deps: deps, CSS: []string{"theme.css", "tailwind/utilities.css"}, Signals: componentSignals[name]}
		for _, f := range reg.Components[name].Files {
			e.Files = append(e.Files, strings.TrimPrefix(f, "components/"))
		}
		sort.Strings(e.Files)
		c.Components = append(c.Components, e)
	}
	return c, nil
}

// JSON returns the catalog as indented JSON.
func JSON() ([]byte, error) {
	c, err := Build()
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(c); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// LLMS returns llms.txt generated from the catalog.
func LLMS() ([]byte, error) {
	c, err := Build()
	if err != nil {
		return nil, err
	}
	var b strings.Builder
	b.WriteString("# DatastarUI\n\n")
	b.WriteString("DatastarUI components are copied into an app as templ source so they can be customized. Only github.com/coreycole/datastarui/ds is imported as a Go package.\n\n")
	b.WriteString("## Install\n\n")
	b.WriteString("Run from the app directory. The module path comes from go.mod and the target defaults to ./ui/dsui.\n\n")
	b.WriteString("    datastarui add button input form\n\n")
	b.WriteString("Then import the copy, for example example.com/app/ui/dsui/button, run go tool templ generate, and import ui/dsui/theme.css from the app Tailwind entry.\n\n")
	b.WriteString("Other commands: datastarui list [--json], datastarui show <name> [--json], datastarui diff [--patch], datastarui update [name...], datastarui doctor.\n\n")
	b.WriteString("## Components\n\n")
	for _, e := range c.Components {
		fmt.Fprintf(&b, "- %s: %s %s\n", e.Name, e.Description, e.Snippet)
		if len(e.Signals.Fields) > 0 || len(e.Signals.Events) > 0 {
			fmt.Fprintf(&b, "  signals(%s=%s): [%s]; events: [%s]\n", e.Signals.Prop, e.Signals.Default, strings.Join(e.Signals.Fields, ", "), strings.Join(e.Signals.Events, ", "))
		}
	}
	return []byte(b.String()), nil
}
