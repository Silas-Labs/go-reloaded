package main

import (
	"os"
	"regexp"
	"strings"
)

var OUTPUTFILE = ""

func readFromCLI() string {
	args := os.Args[1:]

	//Check arguments length if 2
	if len(args) != 2 {
		return "Check arguments and try again"
	}
	OUTPUTFILE = args[1]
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

	textToFormat := string(fileContent)

	return textToFormat
}

func CleanString(input string) string {

	var (
	reMultiSpace = regexp.MustCompile(`\s+`)
	// Fixes punctuation: ensures space AFTER, but allows logic to remove it later if needed
	rePunct = regexp.MustCompile(`\s*([,.!?;:])\s*`)
	// Fixes Opening Quotes: Ensures space BEFORE, but NO space AFTER
	reOpenQuote = regexp.MustCompile(`\s*(["'])\s+`)
	// Fixes Closing Quotes: Ensures NO space BEFORE
	reCloseQuote = regexp.MustCompile(`\s+([,.!?;:])?\s*(["'])`)
)

	// 1. Collapse all whitespace
	res := reMultiSpace.ReplaceAllString(input, " ")

	// 2. Fix general punctuation (e.g., "Wilson: '" -> "Wilson: '")
	res = rePunct.ReplaceAllString(res, "$1 ")

	// 3. Handle opening quotes (Remove space after: ' I am -> 'I am)
	// We look for a quote preceded by a space and followed by a space
	res = reOpenQuote.ReplaceAllString(res, " $1")

	// 4. Handle closing quotes (Remove space before: raincoat . ' -> raincoat.')
	// This ensures the punctuation and quote are flush
	res = reCloseQuote.ReplaceAllString(res, "$1$2")

	return strings.TrimSpace(res)
}

