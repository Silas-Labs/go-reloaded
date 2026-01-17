package main

import (
	"strconv"
	"strings"
)

/*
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
				fmt.Println("LOWER: ",catted)
				finalText := ""
				testSlice = testSlice[:x-index-1]
				for _, v := range toEdit {
					finalText += toLower(v) + " "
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
*/
func tagProcessor(text string) string {
	fields := strings.Fields(text)
	result := []string{}

	for i := 0; i < len(fields); i++ {
		v := fields[i]

		// Single-word modifiers
		switch v {
		case "(cap)":
			if len(result) > 0 {
				result[len(result)-1] = capitalizeFirstLetter(result[len(result)-1])
			}
			continue

		case "(up)":
			if len(result) > 0 {
				result[len(result)-1] = toUpper(result[len(result)-1])
			}
			continue

		case "(low)":
			if len(result) > 0 {
				result[len(result)-1] = toLower(result[len(result)-1])
			}
			continue

		case "(bin)":
			if len(result) > 0 {
				result[len(result)-1] = strconv.Itoa(binaryToDecimal(result[len(result)-1]))
			}
			continue

		case "(hex)":
			if len(result) > 0 {
				result[len(result)-1] = strconv.Itoa(hexToDecimal(result[len(result)-1]))
			}
			continue
		}

		// Range modifiers: (cap, N), (up, N), (low, N)
		if strings.HasPrefix(v, "(") && strings.HasSuffix(v, ",") && i+1 < len(fields) {

			tag := strings.TrimSuffix(strings.TrimPrefix(v, "("), ",")

			switch tag {
			case "cap", "up", "low":
				next := fields[i+1]

				if strings.HasSuffix(next, ")") {
					nStr := strings.TrimSuffix(next, ")")
					n, err := strconv.Atoi(nStr)

					if err == nil && n > 0 && len(result) > 0 {
						for j := len(result) - 1; j >= 0 && n > 0; j-- {
							switch tag {
							case "cap":
								result[j] = capitalizeFirstLetter(result[j])
							case "up":
								result[j] = toUpper(result[j])
							case "low":
								result[j] = toLower(result[j])
							}
							n--
						}
						i++ // consume number token
						continue
					}
				}
			}
		}

		// Normal word
		result = append(result, v)
	}

	return punctuationFormatter(result)
}
func punctuationFormatter(tokens []string) string {
	if len(tokens) == 0 {
		return ""
	}

	result := ""
	inQuotes := false

	for i, tok := range tokens {
		// Handle quotes
		if tok == `"` || tok == `'` {
			if inQuotes {
				result += tok
				inQuotes = false
			} else {
				if len(result) > 0 && result[len(result)-1] != ' ' {
					result += " "
				}
				result += tok
				inQuotes = true
			}
			continue
		}

		// Handle punctuation
		if isPunctuation(tok) {
			// Remove any trailing space before punctuation
			if len(result) > 0 && result[len(result)-1] == ' ' {
				result = result[:len(result)-1]
			}

			// Attach punctuation directly
			result += tok

			// Add space after punctuation if it's not the last token
			if i < len(tokens)-1 {
				result += " "
			}
			continue
		}

		// Normal word
		if len(result) > 0 {
			last := result[len(result)-1]
			// Add space before word if previous char is not space or opening quote
			if last != ' ' && last != '"' && last != '\'' {
				result += " "
			}
		}

		result += tok
	}

	return cleanText(result)
}

func isPunctuation(s string) bool {
	switch s {
	case ",", ".", "?", "!", ":", ";":
		return true
	default:
		return false
	}
}


func cleanText(s string) string {
	var result []rune
	space := false

	for _, r := range s {
		// If punctuation: remove space before it
		if isPunctuationRune(r) {
			if len(result) > 0 && result[len(result)-1] == ' ' {
				result = result[:len(result)-1]
			}
			result = append(result, r, ' ')
			space = true
			continue
		}

		// Handle spaces
		if r == ' ' {
			if !space {
				result = append(result, ' ')
				space = true
			}
			continue
		}

		// Normal character
		result = append(result, r)
		space = false
	}

	// Remove trailing space
	if len(result) > 0 && result[len(result)-1] == ' ' {
		result = result[:len(result)-1]
	}

	return string(result)
}

func isPunctuationRune(r rune) bool {
	switch r {
	case ',', '.', '?', '!', ':', ';':
		return true
	default:
		return false
	}
}