package layouts

import "github.com/coreycole/datastarui/components/sidebar"

func GetSidebarSections() []sidebar.SidebarSection {
	return []sidebar.SidebarSection{
		{
			Title: "Components",
			Items: []sidebar.SidebarItem{
				{Title: "Breadcrumb", Href: "/components/breadcrumb"},
				{Title: "Button", Href: "/components/button"},
				{Title: "Calendar", Href: "/components/calendar"},
				{Title: "Card", Href: "/components/card"},
				{Title: "Checkbox", Href: "/components/checkbox"},
				{Title: "Datepicker", Href: "/components/datepicker"},
				{Title: "Dialog", Href: "/components/dialog"},
				{Title: "Dropdown", Href: "/components/dropdown"},
				{Title: "Form", Href: "/components/form"},
				{Title: "Infinite Scroll", Href: "/components/infinitescroll"},
				{Title: "Joystick", Href: "/components/joystick"},
				{Title: "Popover", Href: "/components/popover"},
				{Title: "Select", Href: "/components/select"},
				{Title: "Sheet", Href: "/components/sheet"},
				{Title: "Sidebar", Href: "/components/sidebar"},
				{Title: "Tabs", Href: "/components/tabs"},
				{Title: "Toast", Href: "/components/toast"},
				{Title: "Tooltip", Href: "/components/tooltip"},
			},
		},
	}
}

func getCurrentPath(currentPage string) string {
	switch currentPage {
	case "docs":
		return "/docs"
	case "components":
		return "/components"
	default:
		return "/"
	}
}
