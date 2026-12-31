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
// Dotted signals match nested structs, for example "steer.x" matches
// Steer joystick.State `json:"steer"` with X `json:"x"`.
func AssertBindMatches[T any](t testing.TB, sigs ...ds.PostedSignal) {
	t.Helper()
	tags := map[string]struct{}{}
	jsonTags(reflect.TypeOf((*T)(nil)).Elem(), "", tags, map[reflect.Type]bool{})
	for _, sig := range sigs {
		if _, ok := tags[string(sig)]; !ok {
			t.Fatalf("signal %q is not a json tag on %s", sig, reflect.TypeOf((*T)(nil)).Elem())
		}
	}
}

func jsonTags(typ reflect.Type, prefix string, out map[string]struct{}, visiting map[reflect.Type]bool) {
	for typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}
	if typ.Kind() != reflect.Struct || visiting[typ] {
		return
	}
	visiting[typ] = true
	defer delete(visiting, typ)
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		tag := field.Tag.Get("json")
		name := strings.Split(tag, ",")[0]
		if name == "-" {
			continue
		}
		ft := field.Type
		for ft.Kind() == reflect.Pointer {
			ft = ft.Elem()
		}
		if field.Anonymous && name == "" {
			jsonTags(ft, prefix, out, visiting)
			continue
		}
		if name == "" {
			name = field.Name
		}
		if !field.IsExported() {
			continue
		}
		full := name
		if prefix != "" {
			full = prefix + "." + name
		}
		out[full] = struct{}{}
		if ft.Kind() == reflect.Struct {
			jsonTags(ft, full, out, visiting)
		}
	}
}
