package empty

import "github.com/a-h/templ"

// Props defines an empty state.
type Props struct {
	// Title is the main empty-state text.
	Title string
	// Description is optional supporting text.
	Description string
	// Class adds CSS classes.
	Class string
	// Attributes adds HTML attributes, for example ds.Morph.
	Attributes templ.Attributes
}
