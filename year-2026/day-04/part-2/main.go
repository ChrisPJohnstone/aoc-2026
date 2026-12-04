package main

import (
	"errors"
	"fmt"
	"os"
	"slices"
)

const wildcardChar = "?"

func chunkMatch(s []string, size int) bool {
	// Check if every size'th character matches
	parts := make([][]string, size)
	arrIdx := 0
	for _, char := range s {
		parts[arrIdx] = append(parts[arrIdx], char)
		arrIdx = (arrIdx + 1) % size
	}
	matches := true
	for _, part := range parts {
		chars := []string{}
		for _, char := range part {
			if char == wildcardChar {
				continue
			}
			if slices.Contains(chars, char) {
				continue
			}
			chars = append(chars, char)
		}
		if len(chars) > 1 {
			matches = false
		}
	}
	return matches
}

func nInstructions(barcode []string) (int, error) {
	nChars := len(barcode)
	for i := 1; i <= nChars; i++ {
		if chunkMatch(barcode, i) {
			return i, nil
		}
	}
	return 0, fmt.Errorf("couldn't solve barcode %v", barcode)
}

func main() {
	switch len(os.Args) {
	case 1:
		err := errors.New("no argument provided")
		panic(err)
	case 2:
	default:
		err := errors.New("multiple arguments provided, only one supported")
		panic(err)
	}
	barcodes, err := readData(os.Args[1])
	if err != nil {
		panic(err)
	}
	barcode := []string{}
	for _, b := range barcodes {
		barcode = slices.Concat(barcode, b)
	}
	counter, err := nInstructions(barcode)
	if err != nil {
		panic(err)
	}
	fmt.Printf("%d\n", counter)
}
