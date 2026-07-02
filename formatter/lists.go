package formatter

import (
	"strings"
)

func List(input string) string {
	if len(input) == 0 {
		return ""
	}
	eachText := strings.Fields(input)
	puncs := "*+-"
	for _, punc := range puncs {
		if len(eachText[0]) > 1 && strings.HasPrefix(eachText[0], string(punc)) {
			chars := ""
			word := ""
			for _, char := range eachText[0] {
				if char == punc {
					chars = "-"
				} else {
					word += string(char)
				}
			}
			eachText[0] = chars + " " + word
		}
		if len(eachText[0]) == 1 {
			eachText[0] = "-"
		}
	}
	newString := strings.Fields(strings.Join(eachText, " "))
	return strings.Join(newString, " ")
}

// func main() {
// 	fmt.Println(List("*First item with asterisk"))
// }
