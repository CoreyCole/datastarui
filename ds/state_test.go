package ds

import "testing"

func TestSignalInterface(t *testing.T) {
	var _ Signal = LocalSignal("_move")
	var _ Signal = PostedSignal("steer")

	l := LocalNamespace("move", "_joystick")
	if l != "_move" || l.Path() != "_move" || l.Ref() != "$_move" {
		t.Fatalf("unexpected local namespace: %q", l)
	}
	if got := LocalNamespace("_move", "_joystick"); got != "_move" {
		t.Fatalf("got %q, want _move", got)
	}
	if got := LocalNamespace("", "_joystick"); got != "_joystick" {
		t.Fatalf("got %q, want _joystick", got)
	}
	if got := l.Field("x"); got != "_move.x" || got.Ref() != "$_move.x" {
		t.Fatalf("unexpected local field: %q", got)
	}

	p := PostedNamespace("steer", "joystick")
	if p != "steer" || p.Path() != "steer" || p.Ref() != "$steer" {
		t.Fatalf("unexpected posted namespace: %q", p)
	}
	if got := PostedNamespace("", "joystick"); got != "joystick" {
		t.Fatalf("got %q, want joystick", got)
	}
	if got := p.Field("x"); got != "steer.x" || got.Ref() != "$steer.x" {
		t.Fatalf("unexpected posted field: %q", got)
	}
	mustPanic(t, "PostedNamespace(_steer)", func() { PostedNamespace("_steer", "joystick") })
}

func TestComponentState(t *testing.T) {
	type state struct {
		X      float64 `json:"x"`
		Active bool    `json:"active"`
	}
	got := ComponentState(LocalNamespace("move", "_joystick"), state{})
	want := `{"_move":{"x":0,"active":false}}`
	if got["data-signals"] != want {
		t.Fatalf("got %v, want %s", got["data-signals"], want)
	}
	gotPosted := ComponentState(PostedNamespace("steer", "joystick"), state{X: 0.5, Active: true})
	wantPosted := `{"steer":{"x":0.5,"active":true}}`
	if gotPosted["data-signals"] != wantPosted {
		t.Fatalf("got %v, want %s", gotPosted["data-signals"], wantPosted)
	}
}
