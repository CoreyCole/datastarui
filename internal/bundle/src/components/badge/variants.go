package badge

import "github.com/coreycole/datastarui/utils"

func badgeVariants(variant Variant, className string) string {
	base := "inline-flex items-center justify-center rounded-md border px-2 py-0.5 text-xs font-medium w-fit whitespace-nowrap shrink-0 gap-1 [&>svg]:size-3 overflow-hidden"
	variants := map[Variant]string{
		VariantDefault:     "border-transparent bg-primary text-primary-foreground",
		VariantSecondary:   "border-transparent bg-secondary text-secondary-foreground",
		VariantDestructive: "border-transparent bg-destructive text-white",
		VariantOutline:     "text-foreground",
	}
	if variant == "" {
		variant = VariantDefault
	}
	classes := []string{base}
	if v, ok := variants[variant]; ok {
		classes = append(classes, v)
	}
	if className != "" {
		classes = append(classes, className)
	}
	return utils.TwMerge(classes...)
}
