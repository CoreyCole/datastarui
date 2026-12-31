package button

import "github.com/a-h/templ"

// Variant is a button visual style.
type Variant string

// Size is a button size.
type Size string

const (
	VariantDefault     Variant = "default"
	VariantDestructive Variant = "destructive"
	VariantOutline     Variant = "outline"
	VariantSecondary   Variant = "secondary"
	VariantGhost       Variant = "ghost"
	VariantLink        Variant = "link"

	SizeDefault Size = "default"
	SizeSm      Size = "sm"
	SizeLg      Size = "lg"
	SizeIcon    Size = "icon"
)

// Props is the name copied components use for their arguments.
type Props = ButtonArgs

// ButtonArgs defines the properties for the Button component
type ButtonArgs struct {
	// Variant defines the visual style of the button. Empty means default.
	Variant Variant

	// Size defines the size of the button. Empty means default.
	Size Size

	// AsChild renders wrapper-styled children for compatibility only.
	// It does not transfer attributes into the child element.
	AsChild bool

	// Class allows additional CSS classes to be added
	Class string

	// Attributes allows additional HTML attributes to be added
	Attributes templ.Attributes

	// Disabled makes the button non-interactive
	Disabled bool

	// Type specifies the button type (button, submit, reset)
	Type string
}

// LinkButtonArgs defines the properties for an anchor rendered with button styling.
type LinkButtonArgs struct {
	// Href is the destination URL for the link. Prefer a document-relative
	// "./" path so the link works under a hosted mount prefix.
	Href string

	// Variant defines the visual style of the button link. Empty means default.
	Variant Variant

	// Size defines the size of the button link. Empty means default.
	Size Size

	// Target specifies where to open the linked document.
	Target string

	// Rel specifies the relationship of the target object to the link object.
	Rel string

	// Class allows additional CSS classes to be added.
	Class string

	// Attributes allows additional HTML attributes to be added.
	Attributes templ.Attributes
}
