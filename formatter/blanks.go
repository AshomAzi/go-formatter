package formatter

import (
	"strings"
)

func Blanks(input string) string {
	newBlanks := strings.Fields(input)
	return strings.Join(newBlanks, "")
}


