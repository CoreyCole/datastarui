package card

import "github.com/a-h/templ"

// Props is the name copied components use for their arguments.
type Props = CardArgs

// CardArgs defines the properties for the main Card component
type CardArgs struct {
	// Class allows additional CSS classes to be added
	Class string

	// Attributes allows additional HTML attributes to be added
	Attributes templ.Attributes
}

// CardHeaderArgs defines the properties for the CardHeader component
type CardHeaderArgs struct {
	// Class allows additional CSS classes to be added
	Class string

	// Attributes allows additional HTML attributes to be added
	Attributes templ.Attributes
}

// CardTitleArgs defines the properties for the CardTitle component
type CardTitleArgs struct {
	// Class allows additional CSS classes to be added
	Class string

	// Attributes allows additional HTML attributes to be added
	Attributes templ.Attributes
}

// CardDescriptionArgs defines the properties for the CardDescription component
type CardDescriptionArgs struct {
	// Class allows additional CSS classes to be added
	Class string

	// Attributes allows additional HTML attributes to be added
	Attributes templ.Attributes
}

// CardActionArgs defines the properties for the CardAction component
type CardActionArgs struct {
	// Class allows additional CSS classes to be added
	Class string

	// Attributes allows additional HTML attributes to be added
	Attributes templ.Attributes
}

// CardContentArgs defines the properties for the CardContent component
type CardContentArgs struct {
	// Class allows additional CSS classes to be added
	Class string

	// Attributes allows additional HTML attributes to be added
	Attributes templ.Attributes
}

// CardFooterArgs defines the properties for the CardFooter component
type CardFooterArgs struct {
	// Class allows additional CSS classes to be added
	Class string

	// Attributes allows additional HTML attributes to be added
	Attributes templ.Attributes
}
