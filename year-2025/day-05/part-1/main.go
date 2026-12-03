package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const rangeDelim = "-"

func freshRangeFromString(s string) ([2]int, error) {
	splitIdx := strings.Index(s, rangeDelim)
	left, err := strconv.Atoi(s[:splitIdx])
	if err != nil {
		return [2]int{}, err
	}
	right, err := strconv.Atoi(s[splitIdx+1:])
	if err != nil {
		return [2]int{}, err
	}
	return [2]int{left, right}, nil
}

func isFresh(freshRanges [][2]int, ingredient int) bool {
	for _, freshRange := range freshRanges {
		if ingredient >= freshRange[0] && ingredient <= freshRange[1] {
			return true
		}
	}
	return false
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
	data, err := readData(os.Args[1])
	if err != nil {
		panic(err)
	}
	parts := strings.Split(data, "\n\n")
	freshRanges := [][2]int{}
	for line := range strings.SplitSeq(parts[0], "\n") {
		freshRange, err := freshRangeFromString(line)
		if err != nil {
			panic(err)
		}
		freshRanges = append(freshRanges, freshRange)
	}
	counter := 0
	for ingredientStr := range strings.SplitSeq(parts[1], "\n") {
		ingredient, err := strconv.Atoi(ingredientStr)
		if err != nil {
			// TODO: I'm getting a blank line at EOF that I'm too lazy to handle
			// panic(err)
			continue
		}
		if isFresh(freshRanges, ingredient) {
			counter += 1
		}
	}
	fmt.Printf("%d\n", counter)
}
