package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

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