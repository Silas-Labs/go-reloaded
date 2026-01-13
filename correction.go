package main

import (
	"os"
	"fmt"
)

func correctText() string{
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

	correctedText := ""
	textToFormat := string(fileContent)



	for x:=0;x<len(textToFormat);x++{
		if textToFormat[x] == '(' && textToFormat[x+1] == 'c' && textToFormat[x+2] == 'a' &&  textToFormat[x+3] == 'p'{
			if textToFormat[x+4] == ')' {
				fmt.Println(string(textToFormat[:x-1]))
				

			} else if textToFormat[x+3] == ',' {
				
			}
			fmt.Print(" ")
		}else {
			correctedText += string(textToFormat[x])
		}
	}
	
	
	fmt.Println(correctedText)
	return "Silas"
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