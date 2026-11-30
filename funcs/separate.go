package funcs

import (
	"strings"
)

func SeparateFilter(fields string) ([]string, []string) {
	var withoutDots []string
	var withDots []string

	// Single-field input flows through the same split loop: Split on ","
	// yields one element, so no special case is needed.
	for _, field := range strings.Split(fields, ",") {
		if strings.Contains(field, ".") {
			withDots = append(withDots, field)
		} else {
			withoutDots = append(withoutDots, field)
		}
	}

	return withoutDots, withDots
}
