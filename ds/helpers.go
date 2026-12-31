package ds

import (
	"fmt"
	"net/url"

	"github.com/a-h/templ"
)

// Ref returns the "$" reference for a posted signal, for use in expressions.
func (s PostedSignal) Ref() string { return "$" + string(s) }

// Path returns the signal path without the "$" prefix.
func (s PostedSignal) Path() string { return string(s) }

// Ref returns the "$" reference for a local signal, for use in expressions.
func (s LocalSignal) Ref() string { return "$" + string(s) }

// Path returns the signal path without the "$" prefix.
func (s LocalSignal) Path() string { return string(s) }

// ClickOption adjusts a click action.
type ClickOption func(*clickConfig)

type clickConfig struct {
	query url.Values
}

// ReplaceQuery appends query parameters to a click action URL.
func ReplaceQuery(params url.Values) ClickOption {
	return func(c *clickConfig) { c.query = params }
}

func withQuery(u RelURL, opts []ClickOption) string {
	var c clickConfig
	for _, opt := range opts {
		if opt != nil {
			opt(&c)
		}
	}
	if len(c.query) == 0 {
		return string(u)
	}
	return string(u) + "?" + c.query.Encode()
}

// ClickPost emits data-on:click="@post('./...')".
func ClickPost(u RelURL, opts ...ClickOption) templ.Attributes {
	return templ.Attributes{"data-on:click": fmt.Sprintf("@post('%s')", withQuery(u, opts))}
}

// ClickGet emits data-on:click="@get('./...')".
func ClickGet(u RelURL, opts ...ClickOption) templ.Attributes {
	return templ.Attributes{"data-on:click": fmt.Sprintf("@get('%s')", withQuery(u, opts))}
}

// InitStreamWith is InitStream with extra query parameters. boot is always set
// from bootID.
func InitStreamWith(u RelURL, bootID string, params url.Values) templ.Attributes {
	q := url.Values{}
	for k, v := range params {
		q[k] = append([]string(nil), v...)
	}
	q.Set("boot", bootID)
	return templ.Attributes{"data-init": fmt.Sprintf("@get('%s?%s')", u, q.Encode())}
}

// Show emits data-show for a local boolean signal.
func Show(sig LocalSignal) templ.Attributes {
	return templ.Attributes{"data-show": sig.Ref()}
}

// ShowExpr emits data-show for an expression such as "$_state === 'play'".
func ShowExpr(expr string) templ.Attributes {
	return templ.Attributes{"data-show": expr}
}

// Text emits data-text for a local signal.
func Text(sig LocalSignal) templ.Attributes {
	return templ.Attributes{"data-text": sig.Ref()}
}

// TextExpr emits data-text for an expression.
func TextExpr(expr string) templ.Attributes {
	return templ.Attributes{"data-text": expr}
}

// ToggleClick flips a local boolean signal on click.
func ToggleClick(sig LocalSignal) templ.Attributes {
	return templ.Attributes{"data-on:click": fmt.Sprintf("%s = !%s", sig.Ref(), sig.Ref())}
}

// Indicator emits data-indicator:<signal> for a local signal that is true
// while a request from this element is in flight.
func Indicator(sig LocalSignal) templ.Attributes {
	return templ.Attributes{"data-indicator:" + sig.Path(): ""}
}

// AriaInvalid emits data-attr:aria-invalid from a local boolean signal.
func AriaInvalid(sig LocalSignal) templ.Attributes {
	return templ.Attributes{"data-attr:aria-invalid": fmt.Sprintf("%s ? 'true' : 'false'", sig.Ref())}
}

// IgnoreMorph emits data-ignore-morph so morphs leave the element alone.
func IgnoreMorph() templ.Attributes {
	return templ.Attributes{"data-ignore-morph": ""}
}

// Href emits href for a document-relative URL.
func Href(u RelURL) templ.Attributes {
	return templ.Attributes{"href": string(u)}
}
