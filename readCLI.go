package main

import "os"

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

func GetOutputFile() {

}
