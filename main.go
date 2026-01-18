package main

import (
	"os"
	"strings"
	"strconv"
	"fmt"
	"log"
	"bufio"
	"unicode"
)

func main() {
	if len(os.Args) < 1 {
		fmt.Println("Error: Empty field")
	}
	path := string(os.Args[1])

	// Open the file.
	file, err := os.Open(path)
	if err != nil {
		log.Fatal(err)
		return
	}
	defer file.Close()

	// Read the contents of the file.
	text := []string{}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		text = append(text, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
		return
	}

	output, Err := os.Create("result.txt")

	if Err != nil {
		log.Fatal(Err)
		return
	}

	text = ProcessData(text)
	_, Err = output.WriteString(strings.Join(text, " "))

	if Err != nil {
		log.Fatal(Err)
		return
	}

}

func ProcessData(text []string) []string {
	finalStuff := []string{}
	for _, item := range text {
		if strings.TrimSpace(item) == "" {
			finalStuff = append(finalStuff, "")
			continue
		}

		bits := strings.Fields(item)

		bits = HexTodec(bits)
		bits = BinaryToDecimal(bits)
		bits = ApplyTransformations(bits)
		bits = CheckForArticle(bits)
		bits = FormatPunctuation(bits)
		bits = AlignQuotes(bits)

		finalStuff = append(finalStuff, strings.Join(bits, " "))
	}
	return finalStuff
}


func AlignQuotes(words []string) []string {
	if len(words) == 0 {
		return words
	}

	text := strings.Join(words, " ")
	runes := []rune(text)
	result := make([]rune, 0, len(runes))
	inQuotes := false

	for i := 0; i < len(runes); i++ {
		r := runes[i]

		if r == '\'' {
			if !inQuotes {
				inQuotes = true
				if len(result) > 0 && result[len(result)-1] == ' ' {
					result = result[:len(result)-1]
				}
				result = append(result, r)
			} else {
				inQuotes = false
				if len(result) > 0 && result[len(result)-1] == ' ' {
					result = result[:len(result)-1]
				}
				result = append(result, r)
				if i+1 < len(runes) {
					next := runes[i+1]
					if (next >= 'a' && next <= 'z') || (next >= 'A' && next <= 'Z') || next == '\'' {
						result = append(result, ' ')
					}
				}
			}
		} else if r == ',' && inQuotes {
			if len(result) > 0 && result[len(result)-1] == ' ' {
				result = result[:len(result)-1]
			}
			result = append(result, r)
		} else if r == ':' && i+1 < len(runes) && runes[i+1] == ' ' {
			result = append(result, r, ' ')
			i++
		} else {
			result = append(result, r)
		}
	}

	finalText := string(result)

	finalText = strings.ReplaceAll(finalText, " '", "'")
	finalText = strings.ReplaceAll(finalText, "' ", " '")

	return strings.Fields(finalText)
}

func CheckForArticle(s []string) []string {
	if len(s) < 2 {
		return s
	}

	mapArticles := map[string]bool{
		"a": true, "e": true, "i": true, "o": true, "u": true, "h": true,
		"A": true, "E": true, "I": true, "O": true, "U": true, "H": true,
	}

	for i, char := range s {
		if char == "a" || char == "A" {
			if _, exists := mapArticles[string(s[i+1][0])]; exists {
				s[i] = "an"
			}
		}
	}
	return s
}

func HexTodec(splitted []string) []string {

	for i := 0; i < len(splitted); i++ {
		if splitted[i] == "(hex)" && i > 0 {
			val, err := strconv.ParseInt(splitted[i-1], 16, 64)
			if err == nil {
				splitted[i-1] = strconv.FormatInt(val, 10)
			}
			splitted = append(splitted[:i], splitted[i+1:]...)
			i--
		}
	}

	return splitted

}

func BinaryToDecimal(bin []string) []string {

	for i := 0; i < len(bin); i++ {

		if bin[i] == "(bin)" {

			bins, err := strconv.ParseInt(bin[i-1], 2, 64)
			if err == nil {
				bin[i-1] = strconv.FormatInt(bins, 10)
			}

			bin = append(bin[:i], bin[i+1:]...)
			i--
		}

	}
	return bin
}

func ApplyTransformations(tokens []string) []string {
	operations := map[string]func(string) string{
		"cap": capitalizeSingle,
		"up":  uppercaseSingle,
		"low": lowercaseSingle,
	}

	index := 0
	for index < len(tokens) {
		if !strings.Contains(tokens[index], "(") {
			index++
			continue
		}

		startIndex := index
		rawCommand := tokens[index]
		endIndex := index

		for !strings.Contains(tokens[endIndex], ")") {
			endIndex++
			if endIndex >= len(tokens) {
				break
			}
			rawCommand += tokens[endIndex]
		}

		processedCommand := rawCommand

		closingBracketPos := strings.Index(processedCommand, ")")
		trailingPunctuation := ""
		if closingBracketPos != -1 && closingBracketPos+1 < len(processedCommand) {
			trailingPunctuation = processedCommand[closingBracketPos+1:]
			processedCommand = processedCommand[:closingBracketPos+1]
		}

		processedCommand = strings.TrimPrefix(processedCommand, "(")
		processedCommand = strings.TrimSuffix(processedCommand, ")")

		commandParts := strings.Split(processedCommand, ",")

		actionKey := strings.TrimSpace(commandParts[0])
		transformFunc, exists := operations[actionKey]
		if !exists {
			index++
			continue
		}

		if len(commandParts) == 1 {
			if startIndex-1 >= 0 {
				tokens[startIndex-1] = transformFunc(tokens[startIndex-1])
			}
		}

		if len(commandParts) == 2 {
			lookbackCount, parseErr := strconv.Atoi(strings.TrimSpace(commandParts[1]))
			if parseErr == nil && lookbackCount > 0 {
				applyFrom := startIndex - lookbackCount
				if applyFrom < 0 {
					applyFrom = 0
				}
				for j := applyFrom; j < startIndex; j++ {
					tokens[j] = transformFunc(tokens[j])
				}
			}
		}

		if trailingPunctuation != "" {
			tokens[startIndex] = trailingPunctuation
			copy(tokens[startIndex+1:], tokens[endIndex+1:])
			tokens = tokens[:len(tokens)-(endIndex-startIndex)]
			index = startIndex + 1
		} else {
			copy(tokens[startIndex:], tokens[endIndex+1:])
			tokens = tokens[:len(tokens)-(endIndex-startIndex+1)]
			index = startIndex
		}
	}

	return tokens
}

func capitalizeSingle(input string) string {
	for i, character := range input {
		if unicode.IsLetter(character) {
			return input[:i] + strings.ToUpper(string(character)) + strings.ToLower(input[i+1:])
		}
	}
	return input
}

func uppercaseSingle(input string) string {
	return strings.ToUpper(input)
}

func lowercaseSingle(input string) string {
	return strings.ToLower(input)
}

func FormatPunctuation(words []string) []string {
	punct := "!.,?:;"
	result := make([]string, 0, len(words))

	for _, word := range words {
		if len(word) == 1 && strings.ContainsAny(word, punct) {
			if len(result) > 0 {
				result[len(result)-1] += word
			} else {
				result = append(result, word)
			}
		} else {
			result = append(result, word)
		}
	}

	text := strings.Join(result, " ")

	for _, p := range punct {
		char := string(p)
		text = strings.ReplaceAll(text, " "+char, char)
	}

	text = addSpacesAfterPunctuation(text)

	text = handlePunctuationGroups(text)

	text = smartSentenceCapitalization(text)

	return strings.Fields(text)
}

func addSpacesAfterPunctuation(text string) string {
	runes := []rune(text)
	result := make([]rune, 0, len(runes))

	for i := 0; i < len(runes); i++ {
		r := runes[i]
		result = append(result, r)

		if strings.ContainsRune(".,!?:;", r) {
			if i+1 < len(runes) {
				next := runes[i+1]

				if unicode.IsLetter(next) && next != '\'' &&
					!strings.ContainsRune(".,!?:;", next) {
					result = append(result, ' ')
				}
			}
		}
	}

	return string(result)
}

func handlePunctuationGroups(text string) string {
	runes := []rune(text)
	result := make([]rune, 0, len(runes))

	i := 0
	for i < len(runes) {
		r := runes[i]
		result = append(result, r)

		if strings.ContainsRune(".,!?:;", r) {
			j := i + 1
			for j < len(runes) && strings.ContainsRune(".,!?:;", runes[j]) {
				result = append(result, runes[j])
				j++
			}
			if j > i+1 {
				i = j - 1
			}
		}

		i++
	}

	return string(result)
}

func smartSentenceCapitalization(text string) string {
	runes := []rune(text)
	capitalizeNext := true

	for i, r := range runes {
		if capitalizeNext && unicode.IsLetter(r) {
			runes[i] = unicode.ToUpper(r)
			capitalizeNext = false
		}

		if r == '.' || r == '!' || r == '?' {
			isEndOfSentence := false

			if i+1 < len(runes) {
				next := runes[i+1]
				if next == ' ' || i+1 == len(runes)-1 {
					isEndOfSentence = true
				}
			} else {
				isEndOfSentence = true
			}

			if isEndOfSentence {
				capitalizeNext = true
			}
		}

		if r == ':' || (i > 0 && runes[i-1] == '.' && i > 1 && runes[i-2] == '.' && i > 2 && runes[i-3] == '.') {
			capitalizeNext = false
		}
	}

	return string(runes)
}