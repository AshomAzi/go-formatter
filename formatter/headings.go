package formatter

import (
	"strings"
)

func Headings(text string) string {
	eachText := strings.Fields(text)
	chars := ""
	title := ""
	if strings.HasPrefix(eachText[0], "#") {
		for _, char := range eachText[0] {
			if string(char) == "#" {
				chars += string(char)
			} else {
				title += string(char)
			}
		}
	}
	eachText[0] = (chars+" "+ title)
	return strings.Join(eachText, " ")
}

