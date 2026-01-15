package main

import (
	"os"
	"strings"
	"regexp"
	"fmt"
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

func correctText()  {
	fields := strings.Fields(textToFormat)
	catted :=""
	lowExp := regexp.MustCompile(`^\(cap,\s*(\d+)\)$`)
	for x:=0; x<len(fields)-1;x++ {
		if fields[x+1] == "(cap)" {
			catted += capitalizeFirstLetter(fields[x])+" "
			x=x+1
		} else if lowExp.MatchString(fields[x]){
				catted += "-----------"
				x=x+1
		} else if fields[x+1] == "(up)"{
			catted += toUpper(fields[x])
			x=x+1

		} else if fields[x+1] == "(low)"{
			catted += toLower(fields[x])
			x=x+1

		} else if fields[x+1] == "(hex)"{
			catted+=fmt.Sprintf("%d",hexToDecimal(fields[x]))+" "
			x=x+1
			

		} else if fields[x+1] == "(bin)"{
			catted+=fmt.Sprintf("%d",binaryToDecimal(fields[x]))+" "
			x=x+1
		}else {
			if x == len(fields)-2 {
			catted += fields[len(fields)-1]
		}else{
			catted += fields[x] +" "
		}
		}
		
	}
	println(catted)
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
	cappedWord :=""
	for _,v := range word {
		if v >= 97 && v <= 122 {
		cappedWord+=string(v-32)
	} else {
		cappedWord+=string(v)
	}
	}

	return cappedWord
}

func toLower(word string) string {
	cappedWord :=""
	for _,v := range word {
		if v >= 97 && v <= 122 {
		cappedWord+=string(v)
	} else {
		cappedWord+=string(v+32)
	}
	}

	return cappedWord
}

func hexToDecimal(num string) int {
	result := 0
	//42 (hex) yields 66
	for i := 0; i <= len(num)-1; i++ {
		result *= 16

		result += int(num[i]-'0')
	}

	return result
}

func binaryToDecimal(num string) int {
	result := 0

	for _,v := range num {
		result *= 2

		result += int(v-'0')
	}
	return result
}

func main() {
	readFromCLI()
	correctText()
}
