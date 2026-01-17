package main

func removeSpaces(text string) string {
	tempWord := ""
	finalText := ""

	for x := 0; x < len(text)-1; x++ {
		if text[x] != ' ' {
			tempWord += string(text[x])
		} else {
			if text[x+1] == ' ' {
				continue
			} else {
				tempWord += string(text[x])
				finalText += tempWord
				tempWord = ""
			}
		}
		if x == len(text)-2 {
			if text[x+1] == ' ' {
				if tempWord != "" {
					finalText += tempWord
				}
			} else {
				finalText += tempWord + string(text[x+1])
			}
		}
	}
	return finalText
}
