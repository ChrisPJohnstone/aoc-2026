package main

import (
	"errors"
	"fmt"
	"os"
	"slices"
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

func isIntersect(a [2]int, b [2]int) bool {
	if b[0] <= a[0] && a[0] <= b[1] {
		return true
	}
	if b[1] <= a[1] && a[1] <= b[0] {
		return true
	}
	if a[0] <= b[0] && b[0] <= a[1] {
		return true
	}
	if a[1] <= b[1] && b[1] <= a[0] {
		return true
	}
	return false
}

func mergeRange(ranges [][2]int, new [2]int) [][2]int {
	for i, r := range ranges {
		if !isIntersect(r, new) {
			continue
		}
		merged := [2]int{min(r[0], new[0]), max(r[1], new[1])}
		ranges = slices.Concat(ranges[:i], ranges[i+1:])
		return mergeRange(ranges, merged)
	}
	return append(ranges, new)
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
		freshRanges = mergeRange(freshRanges, freshRange)
	}
	counter := 0
	for _, freshRange := range freshRanges {
		counter += freshRange[1] - freshRange[0] + 1
	}
	fmt.Printf("%d\n", counter)
}
