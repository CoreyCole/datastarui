package badge

import "github.com/a-h/templ"

// Variant is a badge visual style.
type Variant string

const (
	VariantDefault     Variant = "default"
	VariantSecondary   Variant = "secondary"
	VariantDestructive Variant = "destructive"
	VariantOutline     Variant = "outline"
)

// Props defines a badge.
type Props struct {
	// Variant selects the visual style. Empty means default.
	Variant Variant
	// Class adds CSS classes.
	Class string
	// Attributes adds HTML attributes, for example ds.Morph.
	Attributes templ.Attributes
}
