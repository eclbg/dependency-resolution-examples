package liba

import (
	"fmt"

	"golang.org/x/text/language"
)

func Hello() string {
	tag := language.English
	return fmt.Sprintf("lib-a says hello in %s (x/text v0.14.0)", tag)
}
