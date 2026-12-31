package joystick

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/coreycole/datastarui/ds"
	"github.com/coreycole/datastarui/ds/dstest"
)

func renderHTML(t *testing.T, p Props) string {
	t.Helper()
	var buf bytes.Buffer
	if err := Joystick(p).Render(context.Background(), &buf); err != nil {
		t.Fatalf("render joystick: %v", err)
	}
	return buf.String()
}

func TestJoystickDefaultEventFirst(t *testing.T) {
	html := renderHTML(t, Props{})
	for _, want := range []string{
		`data-dsui="joystick"`,
		`data-dsui-ns="_joystick"`,
		`data-dsui-axis="both"`,
		`data-dsui-deadzone="0.12"`,
		`data-dsui-throttle="0"`,
		`data-dsui-invert-y="false"`,
		`data-dsui-return="true"`,
		`data-dsui-keyboard="true"`,
		`data-active="false"`,
		`role="application"`,
		`aria-label="Virtual joystick"`,
		`dsui-joy-knob`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("default html missing %s:\n%s", want, html)
		}
	}
	// Event-first by default: no Datastar signal sync attributes unless opted in.
	for _, forbid := range []string{"data-signals", "data-on:dsui:joystick:"} {
		if strings.Contains(html, forbid) {
			t.Errorf("default event-first html should not contain %s:\n%s", forbid, html)
		}
	}
}

func TestJoystickAxisVariants(t *testing.T) {
	cases := []struct {
		name string
		axis AxisLock
		want string
	}{
		{"default both", "", `data-dsui-axis="both"`},
		{"explicit both", AxisBoth, `data-dsui-axis="both"`},
		{"x lock", AxisX, `data-dsui-axis="x"`},
		{"y lock", AxisY, `data-dsui-axis="y"`},
		{"unknown falls back to both", AxisLock("diag"), `data-dsui-axis="both"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			html := renderHTML(t, Props{Axis: tc.axis})
			if !strings.Contains(html, tc.want) {
				t.Fatalf("got %s, want %s", html, tc.want)
			}
		})
	}
}

func TestJoystickSyncSignalsLocalAndPosted(t *testing.T) {
	move := Local("move")
	if move.Namespace != "_move" || move.X.Ref() != "$_move.x" || move.Active.Path() != "_move.active" {
		t.Fatalf("unexpected LocalRef: %+v", move)
	}
	html := renderHTML(t, Props{
		Name:           move.Namespace.Path(),
		Label:          "Move stick",
		SyncSignals:    true,
		ThrottleMs:     50,
		SizePx:         128,
		Keyboard:       Bool(false),
		ReturnToCenter: Bool(false),
		DeadZone:       -1,
		Attrs:          ds.Morph("move-stick"),
	})
	for _, want := range []string{
		`id="move-stick"`,
		`data-dsui-ns="_move"`,
		`data-dsui-throttle="50"`,
		`data-dsui-deadzone="0"`,
		`data-dsui-keyboard="false"`,
		`data-dsui-return="false"`,
		`style="--joy-size: 128px"`,
		`data-signals="{&#34;_move&#34;:{&#34;x&#34;:0,&#34;y&#34;:0,&#34;magnitude&#34;:0,&#34;angle&#34;:0,&#34;active&#34;:false}}"`,
		`data-on:dsui:joystick:start="$_move.x = evt.detail.x;`,
		`data-on:dsui:joystick:move=`,
		`data-on:dsui:joystick:end=`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("sync html missing %s:\n%s", want, html)
		}
	}

	// Posted signal set matches nested decode struct via dstest.AssertBindMatches.
	type drivePayload struct {
		Steer State `json:"steer"`
	}
	steer := Posted("steer")
	dstest.AssertBindMatches[drivePayload](t, steer.All()...)

	postedHTML := renderHTML(t, Props{Name: steer.Namespace.Path(), SyncSignals: true})
	if !strings.Contains(postedHTML, `&#34;steer&#34;:{&#34;x&#34;:0`) {
		t.Errorf("posted html missing steer namespace:\n%s", postedHTML)
	}
}

func TestScriptHelper(t *testing.T) {
	var def bytes.Buffer
	if err := Script().Render(context.Background(), &def); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(def.String(), DefaultCDNURL) {
		t.Fatalf("expected DefaultCDNURL in %s", def.String())
	}

	var custom bytes.Buffer
	if err := Script("/js/dsui/joystick.js").Render(context.Background(), &custom); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(custom.String(), `src="/js/dsui/joystick.js"`) {
		t.Fatalf("expected custom src in %s", custom.String())
	}
}
