package ds

import (
	"strings"

	"github.com/a-h/templ"
)

// Signal is satisfied by PostedSignal and LocalSignal.
type Signal interface {
	Ref() string  // "$move.x" or "$_move.x"
	Path() string // "move.x" or "_move.x"
}

// Field returns a nested local signal path such as "_move.x".
func (s LocalSignal) Field(name string) LocalSignal {
	return MustLocal(string(s) + "." + name)
}

// Field returns a nested posted signal path such as "steer.x".
func (s PostedSignal) Field(name string) PostedSignal {
	return MustPosted(string(s) + "." + name)
}

// LocalNamespace normalizes a component's Name prop to a _-prefixed LocalSignal.
// When name is empty, fallback is used. A missing leading "_" is added so
// callers can pass either "move" or "_move".
func LocalNamespace(name, fallback string) LocalSignal {
	ns := strings.TrimSpace(name)
	if ns == "" {
		ns = strings.TrimSpace(fallback)
	}
	if ns != "" && ns[0] != '_' {
		ns = "_" + ns
	}
	return MustLocal(ns)
}

// PostedNamespace normalizes a component's Name prop to a PostedSignal.
// When name is empty, fallback is used. A leading "_" panics because posted
// namespaces are sent in @post JSON bodies.
func PostedNamespace(name, fallback string) PostedSignal {
	ns := strings.TrimSpace(name)
	if ns == "" {
		ns = strings.TrimSpace(fallback)
	}
	return MustPosted(ns)
}

// ComponentState emits data-signals for a component's State struct under its
// signal namespace, matching the JSON shape decoded by datastar.ReadSignals.
func ComponentState(namespace Signal, initial any) templ.Attributes {
	return Signals(map[string]any{namespace.Path(): initial})
}
