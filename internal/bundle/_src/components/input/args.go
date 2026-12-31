package input

import "github.com/a-h/templ"

// Props is the name copied components use for their arguments.
type Props = InputArgs

type InputArgs struct {
	Type        string           // Input type (text, password, email, etc.)
	Class       string           // Additional CSS classes
	Placeholder string           // Placeholder text
	Value       string           // Input value
	Name        string           // Input name attribute
	ID          string           // Input ID attribute
	FormID      string           // Form ID for automatic data-bind (optional)
	Disabled    bool             // Whether input is disabled
	Required    bool             // Whether input is required
	Attributes  templ.Attributes // Additional HTML attributes
}

// EnterKeyHint, AutoComplete and InputMode are set through Attributes:
//
//	Attributes: templ.Attributes{"enterkeyhint": "done", "autocomplete": "off"}
