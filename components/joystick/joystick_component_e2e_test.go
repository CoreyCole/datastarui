package joystick_test

import (
	"fmt"
	"math"
	"strconv"
	"testing"
	"time"

	"github.com/coreycole/datastarui/e2e/runtime"
	"github.com/coreycole/datastarui/e2e/spec"
	"github.com/playwright-community/playwright-go"
)

func joystickPage() spec.Page {
	return spec.Path("/components/joystick")
}

func waitReady(id string) spec.Step {
	return spec.Custom("wait for #"+id+" visible", func(t testing.TB, ctx *runtime.Context) {
		t.Helper()
		loc := ctx.Page.Locator("#" + id)
		if err := loc.WaitFor(playwright.LocatorWaitForOptions{
			State:   playwright.WaitForSelectorStateVisible,
			Timeout: playwright.Float(5000),
		}); err != nil {
			t.Fatalf("joystick #%s not visible: %v", id, err)
		}
		if err := loc.ScrollIntoViewIfNeeded(); err != nil {
			t.Fatalf("scroll #%s: %v", id, err)
		}
	})
}

type readout struct {
	X         float64
	Y         float64
	Active    bool
	LastEvent string
	MoveCount int
}

func getReadout(t testing.TB, page playwright.Page, outID string) readout {
	t.Helper()
	loc := page.Locator("#" + outID)
	get := func(attr string) string {
		v, err := loc.GetAttribute(attr)
		if err != nil {
			t.Fatalf("get %s on #%s: %v", attr, outID, err)
		}
		return v
	}
	x, _ := strconv.ParseFloat(get("data-x"), 64)
	y, _ := strconv.ParseFloat(get("data-y"), 64)
	mc, _ := strconv.Atoi(get("data-move-count"))
	return readout{
		X:         x,
		Y:         y,
		Active:    get("data-active") == "true",
		LastEvent: get("data-last-event"),
		MoveCount: mc,
	}
}

func dispatchPointer(t testing.TB, page playwright.Page, id, eventType string, pointerID int, dxFrac, dyFrac float64, pointerType string) {
	t.Helper()
	_, err := page.Evaluate(`([id, eventType, pointerId, dxFrac, dyFrac, pointerType]) => {
		const el = document.getElementById(id);
		if (!el) throw new Error("missing #" + id);
		const r = el.getBoundingClientRect();
		const cx = r.left + r.width / 2;
		const cy = r.top + r.height / 2;
		const clientX = cx + dxFrac * (r.width / 2);
		const clientY = cy + dyFrac * (r.height / 2);
		el.dispatchEvent(new PointerEvent(eventType, {
			bubbles: true,
			cancelable: true,
			composed: true,
			pointerId,
			pointerType,
			isPrimary: pointerId === 1 || pointerId === 11,
			clientX,
			clientY,
			buttons: eventType === "pointerup" || eventType === "pointercancel" ? 0 : 1,
		}));
	}`, []any{id, eventType, pointerID, dxFrac, dyFrac, pointerType})
	if err != nil {
		t.Fatalf("dispatch %s on #%s: %v", eventType, id, err)
	}
}

func waitFrames(t testing.TB, page playwright.Page, n int) {
	t.Helper()
	_, err := page.Evaluate(`(n) => new Promise((resolve) => {
		let left = n;
		function tick() {
			if (--left <= 0) resolve();
			else requestAnimationFrame(tick);
		}
		requestAnimationFrame(tick);
	})`, n)
	if err != nil {
		t.Fatalf("waitFrames: %v", err)
	}
}

func TestJoystickDragAndReleaseReturnsToZero(t *testing.T) {
	spec.Story(t, "joystick drag on mobile and desktop returns to zero on release").
		Visit(joystickPage()).
		Do(waitReady("joy-2d")).
		Expect(spec.ExpectStep(spec.Custom("mobile-friendly hit area and touch-action:none", func(t testing.TB, ctx *runtime.Context) {
			t.Helper()
			res, err := ctx.Page.Evaluate(`() => {
				const el = document.getElementById("joy-2d");
				const cs = getComputedStyle(el);
				const r = el.getBoundingClientRect();
				return { touchAction: cs.touchAction, width: r.width, height: r.height };
			}`)
			if err != nil {
				t.Fatalf("inspect styles: %v", err)
			}
			m := res.(map[string]any)
			if m["touchAction"] != "none" {
				t.Errorf("expected touch-action: none, got %v", m["touchAction"])
			}
			var w float64
			switch v := m["width"].(type) {
			case float64:
				w = v
			case int:
				w = float64(v)
			}
			if w < 100 {
				t.Errorf("expected generous hit area >= 100px, got %.1f", w)
			}
		}))).
		Do(spec.Custom("drag 2D joystick upper-right with rapid moves and release", func(t testing.TB, ctx *runtime.Context) {
			t.Helper()
			pt := "mouse"
			if vp := ctx.Page.ViewportSize(); vp != nil && vp.Width <= 500 {
				pt = "touch"
			}
			dispatchPointer(t, ctx.Page, "joy-2d", "pointerdown", 1, 0, 0, pt)
			// Fire 8 rapid pointermove events in the same tick; rAF coalescing should emit <= 2 moves
			// and keep the final value (0.9, -0.9).
			for i := 1; i <= 8; i++ {
				frac := 0.1 * float64(i)
				if i == 8 {
					frac = 0.9
				}
				dispatchPointer(t, ctx.Page, "joy-2d", "pointermove", 1, frac, -frac, pt)
			}
			waitFrames(t, ctx.Page, 3)

			r := getReadout(t, ctx.Page, "joy-2d-out")
			if !r.Active {
				t.Errorf("expected active=true while dragging, got %+v", r)
			}
			if r.X < 0.5 || r.Y < 0.5 {
				t.Errorf("expected upper-right drag x>0.5 y>0.5, got x=%.3f y=%.3f", r.X, r.Y)
			}
			if r.MoveCount < 1 || r.MoveCount > 2 {
				t.Errorf("expected rAF-coalesced move count 1..2 for 8 synchronous moves, got %d", r.MoveCount)
			}

			dispatchPointer(t, ctx.Page, "joy-2d", "pointerup", 1, 0.9, -0.9, pt)
			waitFrames(t, ctx.Page, 2)

			end := getReadout(t, ctx.Page, "joy-2d-out")
			if end.Active || end.X != 0 || end.Y != 0 || end.LastEvent != "end" {
				t.Errorf("expected zeroed end state after release, got %+v", end)
			}
		})).
		Expect(spec.ExpectStep(spec.ConsoleClean())).
		Run()
}

func TestJoystickAxisLockPointerAndKeyboard(t *testing.T) {
	spec.Story(t, "joystick axis lock constrains pointer and keyboard input").
		Visit(joystickPage()).
		Do(waitReady("joy-x")).
		Do(spec.Custom("AxisX locks pointer and ignores vertical keys", func(t testing.TB, ctx *runtime.Context) {
			t.Helper()
			dispatchPointer(t, ctx.Page, "joy-x", "pointerdown", 2, 0, 0, "touch")
			dispatchPointer(t, ctx.Page, "joy-x", "pointermove", 2, 0.9, -0.9, "touch")
			waitFrames(t, ctx.Page, 2)

			r := getReadout(t, ctx.Page, "joy-x-out")
			if !r.Active || r.X < 0.7 || r.Y != 0 {
				t.Errorf("AxisX pointer drag expected x>0.7 y=0 active=true, got %+v", r)
			}
			dispatchPointer(t, ctx.Page, "joy-x", "pointerup", 2, 0.9, -0.9, "touch")

			// Focus and press vertical keys (must be ignored)
			if err := ctx.Page.Locator("#joy-x").Focus(); err != nil {
				t.Fatalf("focus #joy-x: %v", err)
			}
			_ = ctx.Page.Keyboard().Down("ArrowUp")
			_ = ctx.Page.Keyboard().Down("KeyW")
			waitFrames(t, ctx.Page, 2)
			r = getReadout(t, ctx.Page, "joy-x-out")
			if r.Active || r.X != 0 || r.Y != 0 {
				t.Errorf("AxisX should ignore ArrowUp/KeyW, got %+v", r)
			}
			_ = ctx.Page.Keyboard().Up("ArrowUp")
			_ = ctx.Page.Keyboard().Up("KeyW")

			// Press horizontal key (must work)
			_ = ctx.Page.Keyboard().Down("ArrowRight")
			waitFrames(t, ctx.Page, 2)
			r = getReadout(t, ctx.Page, "joy-x-out")
			if !r.Active || r.X != 1 || r.Y != 0 {
				t.Errorf("AxisX ArrowRight expected x=1 y=0 active=true, got %+v", r)
			}
			_ = ctx.Page.Keyboard().Up("ArrowRight")
			waitFrames(t, ctx.Page, 2)
			r = getReadout(t, ctx.Page, "joy-x-out")
			if r.Active || r.X != 0 || r.Y != 0 {
				t.Errorf("AxisX keyup expected zero, got %+v", r)
			}
		})).
		Do(waitReady("joy-y")).
		Do(spec.Custom("AxisY locks pointer and ignores horizontal keys", func(t testing.TB, ctx *runtime.Context) {
			t.Helper()
			dispatchPointer(t, ctx.Page, "joy-y", "pointerdown", 3, 0, 0, "touch")
			dispatchPointer(t, ctx.Page, "joy-y", "pointermove", 3, 0.9, -0.9, "touch")
			waitFrames(t, ctx.Page, 2)

			r := getReadout(t, ctx.Page, "joy-y-out")
			if !r.Active || r.X != 0 || r.Y < 0.7 {
				t.Errorf("AxisY pointer drag expected x=0 y>0.7 active=true, got %+v", r)
			}
			dispatchPointer(t, ctx.Page, "joy-y", "pointerup", 3, 0.9, -0.9, "touch")

			if err := ctx.Page.Locator("#joy-y").Focus(); err != nil {
				t.Fatalf("focus #joy-y: %v", err)
			}
			_ = ctx.Page.Keyboard().Down("ArrowLeft")
			_ = ctx.Page.Keyboard().Down("KeyA")
			waitFrames(t, ctx.Page, 2)
			r = getReadout(t, ctx.Page, "joy-y-out")
			if r.Active || r.X != 0 || r.Y != 0 {
				t.Errorf("AxisY should ignore ArrowLeft/KeyA, got %+v", r)
			}
			_ = ctx.Page.Keyboard().Up("ArrowLeft")
			_ = ctx.Page.Keyboard().Up("KeyA")

			_ = ctx.Page.Keyboard().Down("KeyW")
			waitFrames(t, ctx.Page, 2)
			r = getReadout(t, ctx.Page, "joy-y-out")
			if !r.Active || r.X != 0 || r.Y != 1 {
				t.Errorf("AxisY KeyW expected x=0 y=1 active=true, got %+v", r)
			}
			_ = ctx.Page.Keyboard().Up("KeyW")
			waitFrames(t, ctx.Page, 2)
			r = getReadout(t, ctx.Page, "joy-y-out")
			if r.Active || r.X != 0 || r.Y != 0 {
				t.Errorf("AxisY keyup expected zero, got %+v", r)
			}
		})).
		Expect(spec.ExpectStep(spec.ConsoleClean())).
		Run()
}

func TestJoystickKeyboard2DAndEscapeReset(t *testing.T) {
	spec.Story(t, "joystick 2D keyboard diagonal and Escape reset").
		Visit(joystickPage()).
		Do(waitReady("joy-2d")).
		Do(spec.Custom("hold KeyD + KeyW then Escape", func(t testing.TB, ctx *runtime.Context) {
			t.Helper()
			if err := ctx.Page.Locator("#joy-2d").Focus(); err != nil {
				t.Fatalf("focus #joy-2d: %v", err)
			}
			_ = ctx.Page.Keyboard().Down("KeyD")
			_ = ctx.Page.Keyboard().Down("KeyW")
			waitFrames(t, ctx.Page, 2)

			r := getReadout(t, ctx.Page, "joy-2d-out")
			if !r.Active || math.Abs(r.X-0.7071) > 0.02 || math.Abs(r.Y-0.7071) > 0.02 {
				t.Errorf("expected normalized diagonal ~(0.7071, 0.7071), got %+v", r)
			}

			_ = ctx.Page.Keyboard().Press("Escape")
			_ = ctx.Page.Keyboard().Up("KeyD")
			_ = ctx.Page.Keyboard().Up("KeyW")
			waitFrames(t, ctx.Page, 2)

			end := getReadout(t, ctx.Page, "joy-2d-out")
			if end.Active || end.X != 0 || end.Y != 0 || end.LastEvent != "end" {
				t.Errorf("expected Escape to reset to zero, got %+v", end)
			}
		})).
		Expect(spec.ExpectStep(spec.ConsoleClean())).
		Run()
}

func TestJoystickDualStickIndependentMultiTouch(t *testing.T) {
	spec.Story(t, "two joysticks operate independently with distinct pointer IDs").
		Visit(joystickPage()).
		Do(waitReady("joy-left")).
		Do(waitReady("joy-right")).
		Do(spec.Custom("drag left and right sticks simultaneously then release independently", func(t testing.TB, ctx *runtime.Context) {
			t.Helper()
			dispatchPointer(t, ctx.Page, "joy-left", "pointerdown", 11, 0, 0, "touch")
			dispatchPointer(t, ctx.Page, "joy-right", "pointerdown", 22, 0, 0, "touch")
			dispatchPointer(t, ctx.Page, "joy-left", "pointermove", 11, -0.9, 0, "touch")
			dispatchPointer(t, ctx.Page, "joy-right", "pointermove", 22, 0, -0.9, "touch")
			waitFrames(t, ctx.Page, 3)

			left := getReadout(t, ctx.Page, "joy-left-out")
			right := getReadout(t, ctx.Page, "joy-right-out")
			if !left.Active || left.X > -0.7 {
				t.Errorf("expected left stick dragged left (x<-0.7, active), got %+v", left)
			}
			if !right.Active || right.Y < 0.7 {
				t.Errorf("expected right stick dragged up (y>0.7, active), got %+v", right)
			}

			// Release ONLY left stick; right stick must stay active!
			dispatchPointer(t, ctx.Page, "joy-left", "pointerup", 11, -0.9, 0, "touch")
			waitFrames(t, ctx.Page, 2)

			left = getReadout(t, ctx.Page, "joy-left-out")
			right = getReadout(t, ctx.Page, "joy-right-out")
			if left.Active || left.X != 0 || left.Y != 0 {
				t.Errorf("expected left stick released to zero, got %+v", left)
			}
			if !right.Active || right.Y < 0.7 {
				t.Errorf("expected right stick unaffected after left release, got %+v", right)
			}

			// Release right stick
			dispatchPointer(t, ctx.Page, "joy-right", "pointerup", 22, 0, -0.9, "touch")
			waitFrames(t, ctx.Page, 2)

			right = getReadout(t, ctx.Page, "joy-right-out")
			if right.Active || right.X != 0 || right.Y != 0 {
				t.Errorf("expected right stick released to zero, got %+v", right)
			}
		})).
		Expect(spec.ExpectStep(spec.ConsoleClean())).
		Run()
}

func TestJoystickOptionalSignalSync(t *testing.T) {
	spec.Story(t, "joystick SyncSignals mirrors values into Datastar signals").
		Visit(joystickPage()).
		Do(waitReady("joy-sync")).
		Do(spec.Custom("drag signal-synced joystick and verify Datastar text bindings", func(t testing.TB, ctx *runtime.Context) {
			t.Helper()
			dispatchPointer(t, ctx.Page, "joy-sync", "pointerdown", 31, 0, 0, "mouse")
			dispatchPointer(t, ctx.Page, "joy-sync", "pointermove", 31, 0.9, 0, "mouse")
			// Wait past ThrottleMs (50ms) + rAF for Datastar signal update.
			time.Sleep(150 * time.Millisecond)
			waitFrames(t, ctx.Page, 3)

			xText, err := ctx.Page.Locator("#joy-sync-x").TextContent()
			if err != nil {
				t.Fatalf("read #joy-sync-x: %v", err)
			}
			activeText, err := ctx.Page.Locator("#joy-sync-active").TextContent()
			if err != nil {
				t.Fatalf("read #joy-sync-active: %v", err)
			}
			xVal, _ := strconv.ParseFloat(xText, 64)
			if xVal < 0.7 || activeText != "true" {
				t.Errorf("expected Datastar synced x>0.7 active=true, got x=%q active=%q", xText, activeText)
			}

			dispatchPointer(t, ctx.Page, "joy-sync", "pointerup", 31, 0.9, 0, "mouse")
			time.Sleep(80 * time.Millisecond)
			waitFrames(t, ctx.Page, 2)

			xText, _ = ctx.Page.Locator("#joy-sync-x").TextContent()
			activeText, _ = ctx.Page.Locator("#joy-sync-active").TextContent()
			if xText != "0.00" || activeText != "false" {
				t.Errorf("expected Datastar synced reset x=0.00 active=false, got x=%q active=%q", xText, activeText)
			}
			_ = fmt.Sprintf("verified signal sync")
		})).
		Expect(spec.ExpectStep(spec.ConsoleClean())).
		Run()
}
