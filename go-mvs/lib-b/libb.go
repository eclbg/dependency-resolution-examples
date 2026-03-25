package libb

import (
	"fmt"

	"golang.org/x/text/language"
)

func Hello() string {
	tag := language.Spanish
	return fmt.Sprintf("lib-b says hello in %s (x/text v0.16.0)", tag)
}
