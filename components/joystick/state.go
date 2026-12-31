package joystick

import (
	"fmt"

	"github.com/a-h/templ"
	"github.com/coreycole/datastarui/ds"
)

// State is the JSON shape emitted by data-signals (when SyncSignals is true),
// carried in dsui:joystick:* CustomEvent details, and decoded by datastar.ReadSignals.
type State struct {
	X         float64 `json:"x"`         // [-1, 1], right positive
	Y         float64 `json:"y"`         // [-1, 1], up positive (unless InvertY)
	Magnitude float64 `json:"magnitude"` // [0, 1], 0 inside dead zone
	Angle     float64 `json:"angle"`     // (-pi, pi] radians, atan2(y, x); 0 when inactive
	Active    bool    `json:"active"`    // true while held
}

// LocalRef holds typed local (_-prefixed) signal references for one joystick.
type LocalRef struct {
	Namespace ds.LocalSignal
	X         ds.LocalSignal
	Y         ds.LocalSignal
	Magnitude ds.LocalSignal
	Angle     ds.LocalSignal
	Active    ds.LocalSignal
}

// Local builds local (_-prefixed) signal accessors dropped from @post JSON.
// Accepts "move" or "_move"; empty falls back to DefaultName ("_joystick").
func Local(namespace string) LocalRef {
	ns := ds.LocalNamespace(namespace, DefaultName)
	return LocalRef{
		Namespace: ns,
		X:         ns.Field("x"),
		Y:         ns.Field("y"),
		Magnitude: ns.Field("magnitude"),
		Angle:     ns.Field("angle"),
		Active:    ns.Field("active"),
	}
}

// Signals returns data-signals for this local joystick namespace.
func (r LocalRef) Signals() templ.Attributes {
	return ds.ComponentState(r.Namespace, State{})
}

// PostedRef holds typed posted signal references for a joystick whose state is
// read by a Go handler via datastar.ReadSignals.
type PostedRef struct {
	Namespace ds.PostedSignal
	X         ds.PostedSignal
	Y         ds.PostedSignal
	Magnitude ds.PostedSignal
	Angle     ds.PostedSignal
	Active    ds.PostedSignal
}

// Posted builds posted signal accessors (e.g. Posted("steer").X.Ref() == "$steer.x").
func Posted(namespace string) PostedRef {
	ns := ds.PostedNamespace(namespace, "joystick")
	return PostedRef{
		Namespace: ns,
		X:         ns.Field("x"),
		Y:         ns.Field("y"),
		Magnitude: ns.Field("magnitude"),
		Angle:     ns.Field("angle"),
		Active:    ns.Field("active"),
	}
}

// All returns every posted signal in the set for dstest.AssertBindMatches.
func (r PostedRef) All() []ds.PostedSignal {
	return []ds.PostedSignal{r.X, r.Y, r.Magnitude, r.Angle, r.Active}
}

// Signals returns data-signals for this posted joystick namespace.
func (r PostedRef) Signals() templ.Attributes {
	return ds.ComponentState(r.Namespace, State{})
}

// Initial returns the namespaced initial State map for ds.Signals.
func Initial(namespace string) map[string]State {
	ns := signalNamespace(namespace)
	return map[string]State{ns.Path(): {}}
}

func signalNamespace(name string) ds.Signal {
	if name == "" || name[0] == '_' {
		return ds.LocalNamespace(name, DefaultName)
	}
	return ds.PostedNamespace(name, "joystick")
}

func syncExpr(ns string) string {
	return fmt.Sprintf(
		"$%s.x = evt.detail.x; $%s.y = evt.detail.y; $%s.magnitude = evt.detail.magnitude; $%s.angle = evt.detail.angle; $%s.active = evt.detail.active",
		ns, ns, ns, ns, ns,
	)
}

func rootAttrs(cfg normalizedProps) templ.Attributes {
	groups := make([]templ.Attributes, 0, 6)
	if cfg.SizePx > 0 {
		groups = append(groups, templ.Attributes{
			"style": fmt.Sprintf("--joy-size: %dpx", cfg.SizePx),
		})
	}
	if cfg.SyncSignals {
		ns := signalNamespace(cfg.Name)
		expr := syncExpr(ns.Path())
		groups = append(groups,
			ds.ComponentState(ns, State{}),
			ds.On("dsui:joystick:start", expr),
			ds.On("dsui:joystick:move", expr),
			ds.On("dsui:joystick:end", expr),
		)
	}
	if len(cfg.Attrs) > 0 {
		groups = append(groups, cfg.Attrs)
	}
	return ds.Merge(groups...)
}
