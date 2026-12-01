package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

func isInvalid(id string) bool {
	lenID := len(id)
	if lenID%2 == 1 {
		return false
	}
	midPoint := lenID / 2
	return id[:midPoint] == id[midPoint:]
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
	ranges, err := readData(os.Args[1])
	if err != nil {
		panic(err)
	}
	var start, end int
	counter := 0
	for _, ids := range ranges {
		_, err := fmt.Sscanf(ids, "%d-%d", &start, &end)
		if err != nil {
			panic(err)
		}
		for id := start; id <= end; id++ {
			if isInvalid(strconv.Itoa(id)) {
				counter += id
			}
		}
	}
	fmt.Printf("%d\n", counter)
}
