package main

import "strings"

func vowelCorrect(text string) string {
	word := ""
	textFields := []string{}

	for x := 0; x < len(text); x++ {
		if text[x] != ' ' {
			word += string(text[x])
		} else {
			if word != "" {
				textFields = append(textFields, word)
				word = ""
			}
		}
	}
	textFields = append(textFields, word)

	for i, v := range textFields {
		if v == "a" {
			if i+1 < len(textFields) {
				if textFields[i+1][0] == 'a' ||
					textFields[i+1][0] == 'e' ||
					textFields[i+1][0] == 'i' ||
					textFields[i+1][0] == 'o' ||
					textFields[i+1][0] == 'u' ||
					textFields[i+1][0] == 'A' ||
					textFields[i+1][0] == 'E' ||
					textFields[i+1][0] == 'I' ||
					textFields[i+1][0] == 'O' ||
					textFields[i+1][0] == 'U' {
					textFields[i] = "an"
				}
			}
		} else if v == "an" {
			if i+1 < len(textFields) {
				if textFields[i+1][0] != 'a' ||
					textFields[i+1][0] != 'e' ||
					textFields[i+1][0] != 'i' ||
					textFields[i+1][0] != 'o' ||
					textFields[i+1][0] != 'u' ||
					textFields[i+1][0] != 'A' ||
					textFields[i+1][0] != 'E' ||
					textFields[i+1][0] != 'I' ||
					textFields[i+1][0] != 'O' ||
					textFields[i+1][0] != 'U' {
					textFields[i] = "an"
				}
			}
		}else if v == "An" {
			if i+1 < len(textFields) {
				if textFields[i+1][0] != 'a' ||
					textFields[i+1][0] != 'e' ||
					textFields[i+1][0] != 'i' ||
					textFields[i+1][0] != 'o' ||
					textFields[i+1][0] != 'u' ||
					textFields[i+1][0] != 'A' ||
					textFields[i+1][0] != 'E' ||
					textFields[i+1][0] != 'I' ||
					textFields[i+1][0] != 'O' ||
					textFields[i+1][0] != 'U' {
					textFields[i] = "An"
				}
			}
		}  else if v == "A" {
			if i+1 < len(textFields) {
				if textFields[i+1][0] != 'a' ||
					textFields[i+1][0] != 'e' ||
					textFields[i+1][0] != 'i' ||
					textFields[i+1][0] != 'o' ||
					textFields[i+1][0] != 'u' ||
					textFields[i+1][0] != 'A' ||
					textFields[i+1][0] != 'E' ||
					textFields[i+1][0] != 'I' ||
					textFields[i+1][0] != 'O' ||
					textFields[i+1][0] != 'U' {
					textFields[i] = "An"
				}
			}
		}
	}
	return strings.Join(textFields, " ")
}

