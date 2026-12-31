package dstest_test

import (
	"testing"

	"github.com/coreycole/datastarui/ds"
	"github.com/coreycole/datastarui/ds/dstest"
)

func TestAssertBindMatches(t *testing.T) {
	type in struct {
		Title string `json:"title"`
	}
	dstest.AssertBindMatches[in](t, ds.MustPosted("title"))
}

// recorder is a testing.TB that records a failure instead of failing the run.
type recorder struct {
	testing.TB
	failed bool
}

func (r *recorder) Helper()               {}
func (r *recorder) Fatalf(string, ...any) { r.failed = true }

func TestAssertBindMatchesFailsOnUnknownSignal(t *testing.T) {
	type in struct {
		Title string `json:"title"`
		Skip  string `json:"-"`
	}
	for _, sig := range []ds.PostedSignal{"taskTitle", "Skip", "skip"} {
		rec := &recorder{TB: t}
		dstest.AssertBindMatches[in](rec, ds.MustPosted("title"), sig)
		if !rec.failed {
			t.Errorf("signal %q should not match", sig)
		}
	}
	rec := &recorder{TB: t}
	dstest.AssertBindMatches[*in](rec, ds.MustPosted("title"))
	if rec.failed {
		t.Error("pointer struct should match its json tags")
	}
}

func TestAssertBindMatchesNestedDotPaths(t *testing.T) {
	type stick struct {
		X float64 `json:"x"`
		Y float64 `json:"y"`
	}
	type meta struct {
		Page int `json:"page"`
	}
	type in struct {
		Steer stick  `json:"steer"`
		Ptr   *stick `json:"ptr"`
		meta
		Title string `json:"title"`
	}
	dstest.AssertBindMatches[in](t, ds.MustPosted("steer"), ds.MustPosted("steer.x"), ds.MustPosted("ptr.y"), ds.MustPosted("page"), ds.MustPosted("title"))
	for _, sig := range []ds.PostedSignal{"steer.z", "x", "meta.page"} {
		rec := &recorder{TB: t}
		dstest.AssertBindMatches[in](rec, sig)
		if !rec.failed {
			t.Errorf("signal %q should not match", sig)
		}
	}
}
