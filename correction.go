package main

import (
	"os"
	"fmt"
)

var textToFormat string

func readFromCLI() string{
	args := os.Args[1:]

	//Check arguments length if 2
	if len(args) <= 1 {
		return "Too few arguments"
	} 
	if len(args) >=3 {
		return "Too many arguments"
	}

	//Check for valid input file / open input file
	file, err := os.Open(args[0])
	if err != nil {
		return err.Error()
	}

	///Read file
	fileStat,err := file.Stat()
	if err != nil {
		return err.Error()
	}
	fileSize := fileStat.Size()
	fileContent := make([]byte, fileSize)
	file.Read(fileContent)
	file.Close()
	
	textToFormat= string(fileContent)

	return textToFormat
}

func correctText() string{
	
	correctedText := ""
	
	startPoint := 0

	for x:=startPoint;x<len(textToFormat);x++{
		//Handle Capitalizing
		if textToFormat[x] == '(' && textToFormat[x+1] == 'c' && textToFormat[x+2] == 'a' &&  textToFormat[x+3] == 'p'{
			if textToFormat[x+4] == ')' {
				correctedText+=capitalizeFirstLetter(string(textToFormat[startPoint:x-1]))
				startPoint = x+5

			} else if textToFormat[x+3] == ',' {
				continue
			} else {

			}
		}

		if textToFormat[x] == '(' && textToFormat[x+1] == 'u' && textToFormat[x+2] == 'u' && textToFormat[x+3] == ')' {
			// Handle Uppercasing
		}

		if textToFormat[x] == '(' && textToFormat[x+1] == 'l' && textToFormat[x+2] == 'o' && textToFormat[x+3] == 'w'  && textToFormat[x+4] == ')' {
			// Handle Lowercasing
		}

	}
	
	
	return correctedText
}

func capitalizeFirstLetter(word string) string {
	firstLetter := word[0]
	restOfWord := word[1:]

	if firstLetter >= 97 && firstLetter <=122 {
		firstLetter -= 32
	}

	return string(firstLetter)+restOfWord
} 

func lowerFirstLetter(word string) string {
	firstLetter := word[0]
	restOfWord := word[1:]

	if firstLetter >= 97 && firstLetter <=122 {
		firstLetter -= 32
	}

	return string(firstLetter)+restOfWord
} 

func main() {
	fmt.Println(readFromCLI())
	fmt.Println(correctText())
}