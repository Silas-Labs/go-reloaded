package main

import (
	"os"
	"regexp"
)

func main() {
	text := readFromCLI()
	finalText := tagProcessor(text)
	correctVowel :=CleanString(vowelCorrect(finalText))

	reCleanup := regexp.MustCompile(`(\pP)\s+(\pP)`)
	fixed := reCleanup.ReplaceAllString(correctVowel, "$1$2")
	theText :=""

	for _,j := range fixed {
		if j == ':' {
			theText+=string(j)+" "
		} else {
			theText+= string(j)
		}
	}
	

	outputFile := OUTPUTFILE // you can also read filename from CLI
	if outputFile != "" {
		err := os.WriteFile(outputFile, []byte(theText), 0644)
		if err != nil {
			println("Error writing to file:", err)
			return
		}
	}
}

