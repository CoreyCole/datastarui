package joystick

import (
	"strconv"
	"strings"

	"github.com/a-h/templ"
)

// DefaultName is the deterministic local signal/event namespace used when
// Props.Name is empty.
const DefaultName = "_joystick"

// DefaultCDNURL is the jsDelivr ESM URL for the joystick controller script.
// Consumer apps can pass a pinned commit or tag URL to Script(src) once tagged,
// or self-host the copied ui/dsui/joystick/joystick.js file.
const DefaultCDNURL = "https://cdn.jsdelivr.net/gh/CoreyCole/datastarui@d672e7e77a9e10584f094757951be4941572b79a/components/joystick/joystick.js"

// AxisLock constrains pointer and keyboard input to one or both axes.
type AxisLock string

const (
	AxisBoth AxisLock = "both" // Full 2D 360-degree joystick (default).
	AxisX    AxisLock = "x"    // Horizontal-only (ignores vertical pointer/keys).
	AxisY    AxisLock = "y"    // Vertical-only (ignores horizontal pointer/keys).
)

// Props configures a Joystick instance.
type Props struct {
	// Name is the signal and CustomEvent detail.name namespace (e.g. "_move"
	// for local UI/game state or "steer" for posted state). Defaults to "_joystick".
	Name string

	// Label is the accessible aria-label. Defaults to "Virtual joystick".
	Label string

	// Axis locks movement to both axes (default), x only, or y only for both
	// pointer/touch and keyboard input.
	Axis AxisLock

	// DeadZone is the radial dead zone in [0, 0.5). Zero defaults to 0.12;
	// pass a negative value to disable the dead zone (0).
	DeadZone float64

	// ThrottleMs is the minimum milliseconds between move events.
	// Zero (default) coalesces moves to at most once per animation frame (rAF).
	ThrottleMs int

	// InvertY makes screen-down positive when true. Default false (up = +1).
	InvertY bool

	// ReturnToCenter springs the knob back to (0, 0) on release when nil or true.
	// When false, the knob holds its last position and only sets active = false.
	ReturnToCenter *bool

	// Keyboard enables Arrow/WASD fallback when focused (Escape resets).
	// Defaults to true when nil.
	Keyboard *bool

	// SyncSignals opts into mirroring joystick events into Datastar signals
	// under Name (off by default so games stay event-first with zero signal churn).
	SyncSignals bool

	// SizePx sets an explicit base diameter in pixels. Zero uses responsive CSS sizing.
	SizePx int

	// Class adds extra CSS classes on the root element.
	Class string

	// Attrs merges extra HTML/Datastar attributes onto the root element.
	Attrs templ.Attributes
}

// Bool returns a pointer to v for optional boolean Props fields.
func Bool(v bool) *bool { return &v }

type normalizedProps struct {
	Name           string
	Label          string
	Axis           AxisLock
	DeadZone       float64
	ThrottleMs     int
	InvertY        bool
	ReturnToCenter bool
	Keyboard       bool
	SyncSignals    bool
	SizePx         int
	Class          string
	Attrs          templ.Attributes
}

func normalizeProps(p Props) normalizedProps {
	name := strings.TrimSpace(p.Name)
	if name == "" {
		name = DefaultName
	}
	label := strings.TrimSpace(p.Label)
	if label == "" {
		label = "Virtual joystick"
	}
	axis := p.Axis
	switch axis {
	case AxisBoth, AxisX, AxisY:
	default:
		axis = AxisBoth
	}
	dz := p.DeadZone
	if dz == 0 {
		dz = 0.12
	} else if dz < 0 {
		dz = 0
	} else if dz >= 0.5 {
		dz = 0.49
	}
	throttle := p.ThrottleMs
	if throttle < 0 {
		throttle = 0
	}
	returnToCenter := true
	if p.ReturnToCenter != nil {
		returnToCenter = *p.ReturnToCenter
	}
	keyboard := true
	if p.Keyboard != nil {
		keyboard = *p.Keyboard
	}
	sizePx := p.SizePx
	if sizePx < 0 {
		sizePx = 0
	}
	return normalizedProps{
		Name:           name,
		Label:          label,
		Axis:           axis,
		DeadZone:       dz,
		ThrottleMs:     throttle,
		InvertY:        p.InvertY,
		ReturnToCenter: returnToCenter,
		Keyboard:       keyboard,
		SyncSignals:    p.SyncSignals,
		SizePx:         sizePx,
		Class:          strings.TrimSpace(p.Class),
		Attrs:          p.Attrs,
	}
}

func formatFloat(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

func formatBool(v bool) string {
	if v {
		return "true"
	}
	return "false"
}
