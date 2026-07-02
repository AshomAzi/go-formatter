package formatter

import (
	"strings"
)

func Links(input string) string {
	eachText := strings.Fields(input)
	if len(eachText) < 1 {
		return ""
	}
	for i, str := range eachText {
		if strings.HasSuffix(str, "(") {
			eachText[i] = eachText[i] + eachText[i+1]
			eachText = append(eachText[:i+1], eachText[i+2:]...)
		}
	}
	for i, str := range eachText {
		if strings.HasPrefix(str, ")") {
			eachText[i-1] = eachText[i-1] + eachText[i]
			eachText = eachText[:i]
		}
	}
	return strings.Join(eachText, " ")
}

