package main

import "os"

func main() {
	text:= readFromCLI()
	finalText := tagProcessor(text)
	println(vowelCorrect(finalText))

	outputFile :=OUTPUTFILE // you can also read filename from CLI
	if outputFile !=""{
    err := os.WriteFile(outputFile, []byte(finalText), 0644)
    if err != nil {
        println("Error writing to file:", err)
        return
    }
}
}