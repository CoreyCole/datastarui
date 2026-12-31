// Package registry lists the DatastarUI source files the copy-in CLI copies
// into consumer apps, and the dependencies each component needs to compile.
package registry

import (
	"fmt"
	"slices"
)

// ComponentManifest describes the DatastarUI source files copied for a component.
type ComponentManifest struct {
	Name         string
	Files        []string
	Dependencies []string
	CSS          []string
}

// Registry contains the source-copy manifests for DatastarUI components.
type Registry struct {
	Components map[string]ComponentManifest
}

// ThemeFile is copied to <target>/theme.css on every add.
const ThemeFile = "static/css/theme.css"

// UtilsTwMerge is replaced at copy time by a zero-dependency implementation,
// because the upstream file imports tailwind-merge-go.
const UtilsTwMerge = "utils/tailwind_merge.go"

// Default returns the built-in registry used by the copy CLI.
//
// Every component whose source imports utils depends on "utils". The utils
// set leaves out connect_errors.go (ConnectRPC, protobuf, protovalidate) and
// device.go (Echo), which no copied component uses and which would add module
// dependencies to consumer apps.
func Default() Registry {
	components := map[string]ComponentManifest{
		"badge":          component("badge", []string{"args.go", "badge.templ", "variants.go"}, "utils"),
		"empty":          component("empty", []string{"args.go", "empty.templ"}, "utils"),
		"list":           component("list", []string{"args.go", "list.templ"}),
		"avatar":         component("avatar", []string{"args.go", "avatar.templ"}, "utils"),
		"breadcrumb":     component("breadcrumb", []string{"args.go", "breadcrumb.templ", "fromitems.templ", "variants.go"}, "utils"),
		"button":         component("button", []string{"args.go", "button.templ", "variants.go"}, "utils"),
		"calendar":       component("calendar", []string{"args.go", "calendar.templ", "expressions.go", "variants.go"}, "utils"),
		"card":           component("card", []string{"args.go", "card.templ", "variants.go"}, "utils"),
		"checkbox":       component("checkbox", []string{"args.go", "checkbox.templ", "variants.go"}, "utils"),
		"dateinput":      component("dateinput", []string{"args.go", "dateinput.templ", "expressions.go"}, "input", "utils"),
		"datepicker":     component("datepicker", []string{"README.md", "args.go", "datepicker.templ", "expressions.go", "variants.go"}, "calendar", "dateinput", "utils"),
		"dialog":         component("dialog", []string{"args.go", "dialog.templ", "expressions.go", "variants.go"}, "utils"),
		"dropdown":       component("dropdown", []string{"args.go", "dropdown.templ", "expressions.go", "variants.go"}, "utils"),
		"form":           component("form", []string{"args.go", "form.templ", "variants.go"}, "label", "utils"),
		"infinitescroll": component("infinitescroll", []string{"INTEGRATION.md", "args.go", "infinitescroll.templ", "variants.go"}, "utils"),
		"input":          component("input", []string{"args.go", "input.templ", "variants.go"}, "utils"),
		"joystick":       component("joystick", []string{"joystick.css", "joystick.js", "joystick.templ", "props.go", "state.go"}),
		"label":          component("label", []string{"args.go", "label.templ", "variants.go"}, "utils"),
		"popover":        component("popover", []string{"args.go", "expressions.go", "popover.templ", "variants.go"}, "utils"),
		"select":         component("select", []string{"args.go", "expressions.go", "select.templ", "variants.go"}, "utils"),
		"sheet":          component("sheet", []string{"args.go", "expressions.go", "sheet.templ", "variants.go"}, "utils"),
		"sidebar":        component("sidebar", []string{"args.go", "expressions.go", "hamburger.templ", "sidebar.templ", "variants.go"}, "utils"),
		"tabs":           component("tabs", []string{"args.go", "expressions.go", "tabs.templ", "variants.go"}, "utils"),
		"textarea":       component("textarea", []string{"args.go", "textarea.templ", "variants.go"}, "utils"),
		"themetoggle":    component("themetoggle", []string{"args.go", "themetoggle.templ"}, "utils"),
		"toast":          component("toast", []string{"INTEGRATION.md", "README.md", "args.go", "expressions.go", "toast.templ", "variants.go"}, "utils"),
		"tooltip":        component("tooltip", []string{"args.go", "expressions.go", "tooltip.templ", "variants.go"}, "utils"),
		"utils": {
			Name: "utils",
			Files: []string{
				"utils/anchor.go",
				"utils/context.go",
				"utils/data_class.go",
				"utils/expressions.go",
				"utils/signals.go",
				UtilsTwMerge,
			},
		},
		"tailwind": {
			Name:  "tailwind",
			Files: []string{"tailwind/utilities.css", "tailwind/README.md"},
		},
	}
	return Registry{Components: components}
}

// Names returns every component name an app can ask for, sorted. The shared
// "utils" and "tailwind" sets are included because they can be added directly.
func (r Registry) Names() []string {
	names := make([]string, 0, len(r.Components))
	for name := range r.Components {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

func component(name string, files []string, deps ...string) ComponentManifest {
	paths := make([]string, 0, len(files))
	for _, file := range files {
		paths = append(paths, fmt.Sprintf("components/%s/%s", name, file))
	}
	return ComponentManifest{Name: name, Files: paths, Dependencies: deps}
}

// Resolve returns manifests for names and transitive dependencies.
func (r Registry) Resolve(names []string) ([]ComponentManifest, error) {
	seen := map[string]bool{}
	var out []ComponentManifest
	var visit func(string) error
	visit = func(name string) error {
		if seen[name] {
			return nil
		}
		m, ok := r.Components[name]
		if !ok {
			return UnknownComponentError{Name: name}
		}
		seen[name] = true
		for _, dep := range m.Dependencies {
			if err := visit(dep); err != nil {
				return err
			}
		}
		out = append(out, m)
		return nil
	}
	for _, name := range names {
		if err := visit(name); err != nil {
			return nil, err
		}
	}
	slices.SortFunc(out, func(a, b ComponentManifest) int {
		if a.Name < b.Name {
			return -1
		}
		if a.Name > b.Name {
			return 1
		}
		return 0
	})
	return out, nil
}

// UnknownComponentError reports an unknown component name.
type UnknownComponentError struct{ Name string }

func (e UnknownComponentError) Error() string { return "unknown datastarui component: " + e.Name }
