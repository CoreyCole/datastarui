// Package ds builds Datastar v1 attributes from typed values.
// A posted signal cannot be passed where a local signal is required, and the
// reverse is also a compile error. Action helpers always emit colon syntax
// and submit__prevent. They never clear a signal on the client.
//
// It is the upstream home of vamos v2's pkg/ds. It depends only on templ and
// the standard library: the relative-URL check that lived in vamos pkg/applet
// is inlined here, and Morph accepts any string-like morph ID, so vamos
// page.MorphID values pass without conversion.
package ds

import (
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/a-h/templ"
)

// PostedSignal is a form field the server reads. It must not start with "_".
type PostedSignal string

// LocalSignal is UI-only state. Datastar drops it from JSON @post.
type LocalSignal string

// RelURL is a document-relative URL ("./...").
type RelURL string

// MorphID is a stable element id a page may morph. Morph also accepts other
// string-like ID types, such as vamos page.MorphID.
type MorphID string

var validPosted = regexp.MustCompile(`^[a-z][a-zA-Z0-9]*(\.[a-z][a-zA-Z0-9]*)*$`)
var validLocal = regexp.MustCompile(`^_[a-zA-Z0-9]+(\.[a-zA-Z0-9]+)*$`)

// MustPosted panics when name is not a posted signal.
func MustPosted(name string) PostedSignal {
	if !validPosted.MatchString(name) || strings.Contains(name, "__") {
		panic(fmt.Sprintf("ds: invalid posted signal %q", name))
	}
	return PostedSignal(name)
}

// MustLocal panics when name is not a local signal.
func MustLocal(name string) LocalSignal {
	if !validLocal.MatchString(name) || strings.Contains(name, "__") {
		panic(fmt.Sprintf("ds: invalid local signal %q", name))
	}
	return LocalSignal(name)
}

// rel returns a document-relative URL, or an error. It applies the same rules
// as vamos applet.Rel: every href, src, and Datastar action in a template must
// be a "./" path so the same page works at "/" and under a hosted mount
// prefix. Root-absolute paths, schemes, backslashes, "..", and empty paths
// are rejected.
func rel(path string) (string, error) {
	path = strings.TrimSpace(path)
	path = strings.TrimPrefix(path, "./")
	if path == "" || strings.HasPrefix(path, "/") || strings.Contains(path, "://") || strings.Contains(path, `\`) || strings.Contains(path, "..") {
		return "", fmt.Errorf("ds: URL must be document-relative, not %s", path)
	}
	return "./" + path, nil
}

// Rel returns a document-relative URL. A root-absolute path panics.
func Rel(path string) RelURL {
	u, err := rel(path)
	if err != nil {
		panic(err)
	}
	return RelURL(u)
}

// Relf is Rel with path-escaped arguments.
func Relf(format string, args ...any) RelURL {
	escaped := make([]any, len(args))
	for i, arg := range args {
		escaped[i] = url.PathEscape(fmt.Sprint(arg))
	}
	return Rel(fmt.Sprintf(format, escaped...))
}

// Morph emits id="..." for a declared morph target. An empty id panics.
func Morph[T ~string](id T) templ.Attributes {
	if id == "" {
		panic("ds: empty MorphID")
	}
	return templ.Attributes{"id": string(id)}
}

// Signals emits data-signals from the same struct ReadSignals decodes.
func Signals(v any) templ.Attributes {
	raw, err := json.Marshal(v)
	if err != nil {
		panic(fmt.Sprintf("ds: marshal signals: %v", err))
	}
	if len(raw) == 0 || string(raw) == "null" {
		panic("ds: empty signals")
	}
	return templ.Attributes{"data-signals": string(raw)}
}

// Bind wires a control to a posted signal. A LocalSignal does not compile here.
func Bind(sig PostedSignal) templ.Attributes {
	return templ.Attributes{"data-bind": string(sig)}
}

// BindLocal is the explicit opt-in for a control the server never reads.
func BindLocal(sig LocalSignal) templ.Attributes {
	return templ.Attributes{"data-bind": string(sig)}
}

// SubmitPost emits a JSON @post that always calls prevent.
func SubmitPost(u RelURL) templ.Attributes {
	return templ.Attributes{
		"method":                  "post",
		"data-on:submit__prevent": fmt.Sprintf("@post('%s')", u),
	}
}

// SubmitForm emits a classic form @post. JSON signals stay the default.
func SubmitForm(u RelURL) templ.Attributes {
	return templ.Attributes{
		"method":                  "post",
		"data-on:submit__prevent": fmt.Sprintf("@post('%s', {contentType: 'form'})", u),
	}
}

// InitStream emits the page's one long-lived GET.
func InitStream(u RelURL, bootID string) templ.Attributes {
	q := url.Values{"boot": {bootID}}.Encode()
	return templ.Attributes{
		"data-init": fmt.Sprintf("@get('%s?%s')", u, q),
	}
}

// On is the escape hatch for a rare expression. Submit still goes through SubmitPost.
func On(event, expr string) templ.Attributes {
	if event == "" || strings.Contains(event, "__") && event != "submit__prevent" {
		panic(fmt.Sprintf("ds: bad event %q", event))
	}
	return templ.Attributes{"data-on:" + event: expr}
}

// Attr is the escape hatch for one raw attribute.
func Attr(name, value string) templ.Attributes {
	if name == "" {
		panic("ds: empty attribute")
	}
	return templ.Attributes{name: value}
}

// Merge copies attribute groups. Later keys win.
func Merge(groups ...templ.Attributes) templ.Attributes {
	out := templ.Attributes{}
	for _, group := range groups {
		for key, value := range group {
			out[key] = value
		}
	}
	return out
}
