package main

import (
	"errors"
	"fmt"
	"os"
	"slices"
)

const startPos = 0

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
	curr := startPos
	distance := 0
	for len(instructions) > 0 {
		for i := range waypoints {
			checkFor := curr - i
			if checkFor < 0 {
				checkFor += len(waypoints)
			}
			found := false
			for j, instruction := range instructions {
				if waypoints[checkFor] == instruction {
					found = true
					curr = checkFor
					instructions = slices.Concat(instructions[:j], instructions[j+1:])
					break
				}
			}
			if found {
				distance += len(waypoints) - i
				break
			}
		}
	}
	fmt.Printf("%d\n", distance)
}
