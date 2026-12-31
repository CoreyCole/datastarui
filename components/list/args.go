package list

import "github.com/a-h/templ"

// Props defines a list. The zero value renders a <ul>.
type Props struct {
	// Ordered renders an <ol> instead of a <ul>.
	Ordered bool
	// Class adds CSS classes.
	Class string
	// Attributes adds HTML attributes, for example ds.Morph.
	Attributes templ.Attributes
}

// ItemProps defines one list item.
type ItemProps struct {
	// Class adds CSS classes.
	Class string
	// Attributes adds HTML attributes, for example ds.Morph.
	Attributes templ.Attributes
}
