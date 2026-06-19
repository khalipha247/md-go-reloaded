package main

import (
	"fmt"
	"os"
)

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	text := string(data)

	result := text
	result = HexToDecimal(result)
	result = BinToDecimal(result)
	result = ToUpper(result)
	result = ToLower(result)
	result = CapitalizeFirstletter(result)
	result = LastWordUp(result)
	result = LastWordLow(result)
	result = LastWordCap(result)
	result = FixPunctuation(result)
	result = FixSingleQuotes(result)
	result = FixAandAn(result)

	err = os.WriteFile("output.txt", []byte(result), 0644)
	if err != nil {
		fmt.Println("Error writing file:", err)
		return
	}

	fmt.Println("Done and Succeded! Check output.txt")
}
