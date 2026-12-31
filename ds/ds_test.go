package ds

import (
	"reflect"
	"testing"

	"github.com/a-h/templ"
)

func mustPanic(t *testing.T, name string, f func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Errorf("%s: expected panic", name)
		}
	}()
	f()
}

func TestMustPostedRejectsLocal(t *testing.T) {
	mustPanic(t, "MustPosted(_draft)", func() { MustPosted("_draft") })
}

func TestMustLocalRejectsPosted(t *testing.T) {
	mustPanic(t, "MustLocal(title)", func() { MustLocal("title") })
}

func TestSignalConstructors(t *testing.T) {
	if got := MustPosted("form.title"); got != "form.title" {
		t.Fatalf("%q", got)
	}
	if got := MustLocal("_saving"); got != "_saving" {
		t.Fatalf("%q", got)
	}
	for _, bad := range []string{"", "Title", "a-b", "a__b", "a.", "_x"} {
		mustPanic(t, "MustPosted("+bad+")", func() { MustPosted(bad) })
	}
	for _, bad := range []string{"", "_", "draft", "_a-b", "_a__b"} {
		mustPanic(t, "MustLocal("+bad+")", func() { MustLocal(bad) })
	}
}

func TestRelRejectsRoot(t *testing.T) {
	mustPanic(t, "Rel(/todos)", func() { Rel("/todos") })
}

// TestRelMatchesAppletRules pins the document-relative rules that vamos
// applet.Rel applied before the check moved into this package.
func TestRelMatchesAppletRules(t *testing.T) {
	ok := map[string]RelURL{
		"todos":       "./todos",
		"./todos":     "./todos",
		"  stream  ":  "./stream",
		"todos/1/x":   "./todos/1/x",
		"./a/b?c=d":   "./a/b?c=d",
		"stream#frag": "./stream#frag",
	}
	for in, want := range ok {
		if got := Rel(in); got != want {
			t.Errorf("Rel(%q) = %q, want %q", in, got, want)
		}
	}
	for _, bad := range []string{"", "./", "/", "/todos", "https://x.test/a", "a://b", `a\b`, "../todos", "a/../b", "a/.."} {
		mustPanic(t, "Rel("+bad+")", func() { Rel(bad) })
	}
}

func TestSubmitPostPrevents(t *testing.T) {
	got := SubmitPost(Rel("todos"))
	if got["data-on:submit__prevent"] != "@post('./todos')" {
		t.Fatalf("%v", got)
	}
	if _, ok := got["data-on:submit"]; ok {
		t.Fatal("missing __prevent")
	}
}

func TestSubmitFormPrevents(t *testing.T) {
	got := SubmitForm(Rel("todos"))
	want := templ.Attributes{
		"method":                  "post",
		"data-on:submit__prevent": "@post('./todos', {contentType: 'form'})",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%v", got)
	}
}

func TestInitStream(t *testing.T) {
	got := InitStream(Rel("stream"), "b 1")
	if got["data-init"] != "@get('./stream?boot=b+1')" {
		t.Fatalf("%v", got)
	}
}

func TestBindTypes(t *testing.T) {
	if got := Bind(MustPosted("title")); got["data-bind"] != "title" {
		t.Fatalf("%v", got)
	}
	if got := BindLocal(MustLocal("_draft")); got["data-bind"] != "_draft" {
		t.Fatalf("%v", got)
	}
}

func TestSignalsUsesJSONTags(t *testing.T) {
	type in struct {
		Title string `json:"title"`
	}
	got := Signals(in{})
	if got["data-signals"] != `{"title":""}` {
		t.Fatalf("%v", got)
	}
}

func TestSignalsRejectsEmpty(t *testing.T) {
	mustPanic(t, "Signals(nil)", func() { Signals(nil) })
}

// pageMorphID stands in for vamos page.MorphID: a distinct named string type.
type pageMorphID string

func TestMorphAcceptsStringLikeIDs(t *testing.T) {
	for _, got := range []templ.Attributes{
		Morph("todo-list"),
		Morph(MorphID("todo-list")),
		Morph(pageMorphID("todo-list")),
	} {
		if got["id"] != "todo-list" {
			t.Fatalf("%v", got)
		}
	}
	mustPanic(t, "Morph(empty)", func() { Morph(pageMorphID("")) })
}

func TestRelfEscapes(t *testing.T) {
	got := Relf("todos/%s/toggle", "a/b")
	if got != "./todos/a%2Fb/toggle" {
		t.Fatalf("%s", got)
	}
}

func TestOnColonSyntax(t *testing.T) {
	got := On("click", "$x = 1")
	if got["data-on:click"] != "$x = 1" {
		t.Fatalf("%v", got)
	}
	if got := On("submit__prevent", "@post('./x')"); got["data-on:submit__prevent"] == nil {
		t.Fatalf("%v", got)
	}
	mustPanic(t, "On(click__debounce)", func() { On("click__debounce", "x") })
}
