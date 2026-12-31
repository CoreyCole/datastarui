package copy

// twMergeStub replaces utils/tailwind_merge.go in copied source. The upstream
// file calls github.com/Oudwins/tailwind-merge-go, which consumer apps such as
// Vamos do not depend on. This version joins classes and drops exact
// duplicates; it does not resolve conflicting utilities, so a later class does
// not cancel an earlier one. Override a component's classes by editing the
// copied variants file.
const twMergeStub = `package utils

import "strings"

// TwMerge joins Tailwind classes and drops exact duplicates, keeping the first
// occurrence. Unlike the upstream DatastarUI helper it does not resolve
// conflicting utilities (for example "p-2 p-4" keeps both), so change a
// component's base classes in its variants file instead of overriding them.
func TwMerge(classes ...string) string {
	seen := map[string]bool{}
	var out []string
	for _, class := range classes {
		for _, field := range strings.Fields(class) {
			if seen[field] {
				continue
			}
			seen[field] = true
			out = append(out, field)
		}
	}
	return strings.Join(out, " ")
}
`
