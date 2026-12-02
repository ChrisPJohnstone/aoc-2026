package main

import (
	"errors"
	"fmt"
	"os"
)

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
	instructions, err := readData(os.Args[1])
	if err != nil {
		panic(err)
	}
	waypoints := []string{"r", "o", "y", "g", "b", "v"}
	distance := 0
	for _, next := range instructions {
		for range waypoints {
			distance++
			char := waypoints[distance%len(waypoints)]
			if next == char {
				break
			}
		}
	}
	fmt.Printf("%d\n", distance)
}
