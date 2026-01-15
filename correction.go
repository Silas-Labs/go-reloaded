package main

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

var textToFormat string

func readFromCLI() string {
	args := os.Args[1:]

	//Check arguments length if 2
	if len(args) <= 1 {
		return "Too few arguments"
	}
	if len(args) >= 3 {
		return "Too many arguments"
	}

	//Check for valid input file / open input file
	file, err := os.Open(args[0])
	if err != nil {
		return err.Error()
	}

	///Read file
	fileStat, err := file.Stat()
	if err != nil {
		return err.Error()
	}
	fileSize := fileStat.Size()
	fileContent := make([]byte, fileSize)
	file.Read(fileContent)
	file.Close()

	textToFormat = string(fileContent)

	return textToFormat
}

func correctText() {
	fields := strings.Fields(textToFormat)
	testSlice := []string{}
	catted := ""
	capExp := regexp.MustCompile(`^\(cap,$`)
	lowExp := regexp.MustCompile(`^\(low,$`)
	for x := 0; x < len(fields)-1; x++ {
		if fields[x+1] == "(cap)" {
			catted += capitalizeFirstLetter(fields[x]) + " "
			testSlice = append(testSlice, capitalizeFirstLetter(fields[x]))
			x = x + 1
		} else if capExp.MatchString(fields[x+1]) {
			index, _ := strconv.Atoi(string(fields[x+2][0]))

			toEdit := fields[x-index+1 : x+1]
			finalText := ""
			testSlice = testSlice[:x-index-1]
			for _, v := range toEdit {
				finalText += capitalizeFirstLetter(v) + " "
				testSlice = append(testSlice, toUpper(v))
			}
			catted += finalText
			x = x + 2
		} else if lowExp.MatchString(fields[x+1]) {
			index, _ := strconv.Atoi(string(fields[x+2][0]))
			toEdit := fields[x-index+1 : x+1]
			finalText := ""
			testSlice = testSlice[:x-index-1]
			for _, v := range toEdit {
				finalText += capitalizeFirstLetter(v) + " "
				testSlice = append(testSlice, toLower(v))
			}
			catted += finalText
			x = x + 2
		} else if fields[x+1] == "(up)" {
			catted += toUpper(fields[x])
			testSlice = append(testSlice, toUpper(fields[x]))
			x = x + 1

		} else if fields[x+1] == "(low)" {
			catted += toLower(fields[x])
			testSlice = append(testSlice, toLower(fields[x]))
			x = x + 1

		} else if fields[x+1] == "(hex)" {

			catted += fmt.Sprintf("%d", hexToDecimal(fields[x])) + " "
			testSlice = append(testSlice, fmt.Sprintf("%d", hexToDecimal(fields[x])))
			x = x + 1

		} else if fields[x+1] == "(bin)" {
			catted += fmt.Sprintf("%d", binaryToDecimal(fields[x])) + " "
			testSlice = append(testSlice, fmt.Sprintf("%d", binaryToDecimal(fields[x])))

			x = x + 1
		} else {
			if x == len(fields)-2 {
				catted += fields[len(fields)-1]
				testSlice = append(testSlice, fields[len(fields)-1])
			} else {
				if x == len(fields)-1 {
					testSlice = append(testSlice, fields[len(fields)-1])

				} else {
					catted += fields[x] + " "
					testSlice = append(testSlice, fields[x])
				}
			}
		}

	}
	fmt.Println(strings.Join(testSlice, " "))
}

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

func hexToDecimal(num string) int {
	result := 0
	//42 (hex) yields 66
	for i := 0; i < len(num); i++ {
		result *= 16
		if num[i] >= '0' && num[i] <= '9' {
			result += int(num[i] - '0')
		} else if num[i] >= 'A' && num[i] <= 'F' {
			digit := num[i] - 'A' + 10
			result += int(digit)
		} else if num[i] >= 'a' && num[i] <= 'f' {
			digit := num[i] - 'a' + 10
			result += int(digit)
		}
	}

	return result
}

func binaryToDecimal(num string) int {
	result := 0

	for _, v := range num {
		result *= 2

		result += int(v - '0')
	}
	return result
}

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
					textFields[i] = "a"
				}
			}
		}
	}
	return strings.Join(textFields, " ")
}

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

func main() {

	//correctText()
	fmt.Println(punctuationCorrect(readFromCLI()))
}
