// Package dstest holds test assertions for github.com/coreycole/datastarui/ds.
// They live here, not in ds, so the ds package itself does not import testing.
package dstest

import (
	"reflect"
	"strings"
	"testing"

	"github.com/coreycole/datastarui/ds"
)

// AssertBindMatches fails when a posted signal is not a json tag on T.
func AssertBindMatches[T any](t testing.TB, sigs ...ds.PostedSignal) {
	t.Helper()
	tags := jsonTags(reflect.TypeOf((*T)(nil)).Elem())
	for _, sig := range sigs {
		if _, ok := tags[string(sig)]; !ok {
			t.Fatalf("signal %q is not a json tag on %s", sig, reflect.TypeOf((*T)(nil)).Elem())
		}
	}
}

func jsonTags(typ reflect.Type) map[string]struct{} {
	if typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}
	out := map[string]struct{}{}
	if typ.Kind() != reflect.Struct {
		return out
	}
	for i := 0; i < typ.NumField(); i++ {
		tag := typ.Field(i).Tag.Get("json")
		name := strings.Split(tag, ",")[0]
		if name == "" || name == "-" {
			continue
		}
		out[name] = struct{}{}
	}
	return out
}
