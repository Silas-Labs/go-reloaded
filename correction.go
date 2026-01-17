package main

/*


var textToFormat string











func punctuationCorrect(text string) string {
	finalText := ""
	word := ""
	for x := 0; x < len(text); x++ {
		if text[x] == ' ' {
			if text[x+1] == ' ' {
				finalText += word + " "
				word = ""
				x = x + 1
			} else {
				if text[x+1] == '!' || text[x+1] == '?' ||
					text[x+1] == '.' || text[x+1] == ',' ||
					text[x+1] == ':' || text[x+1] == ';' {
					word += string(text[x+1])
					x = x + 1
				} else {
					finalText += word + " "
					word = ""
				}
			}
		} else {
			if x+1 < len(text) {
				if text[x] == '!' || text[x] == '?' ||
					text[x] == '.' || text[x] == ',' ||
					text[x] == ':' || text[x] == ';' {
					if text[x+1] == '!' || text[x+1] == '?' ||
						text[x+1] == '.' || text[x+1] == ',' ||
						text[x+1] == ':' || text[x+1] == ';' {
						continue
					} else {
						word += string(text[x]) + " "
						x = x + 1
						finalText += word
					}
				} else {
					word += string(text[x])
				}
			} else {
				word += string(text[len(text)-1])
			}
		}

	}
	finalText += word

	return finalText
}




*/
