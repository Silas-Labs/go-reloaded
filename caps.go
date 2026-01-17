package main

func capitalizeFirstLetter(word string) string {
	firstLetter := word[0]
	restOfWord := word[1:]

	if firstLetter >= 97 && firstLetter <= 122 {
		firstLetter -= 32
	}

	return string(firstLetter) + restOfWord
}

func lowerFirstLetter(word string) string {
	firstLetter := word[0]
	restOfWord := word[1:]

	if firstLetter >= 97 && firstLetter <= 122 {
		firstLetter -= 32
	}

	return string(firstLetter) + restOfWord
}

func toUpper(word string) string {
	cappedWord := ""
	for _, v := range word {
		if v >= 97 && v <= 122 {
			cappedWord += string(v - 32)
		} else {
			cappedWord += string(v)
		}
	}

	return cappedWord
}

func toLower(word string) string {
	cappedWord := ""
	for _, v := range word {
		if v >= 97 && v <= 122 {
			cappedWord += string(v)
		} else {
			cappedWord += string(v + 32)
		}
	}

	return cappedWord
}
