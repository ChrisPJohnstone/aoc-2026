package main

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
)

func mergeBeam(beams []int, beam int) []int {
	if slices.Contains(beams, beam) {
		return beams
	}
	return append(beams, beam)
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
	lines, err := readData(os.Args[1])
	if err != nil {
		panic(err)
	}
	maxX := len(lines[0])
	startX := strings.Index(lines[0], startChar)
	beams := []int{startX}
	counter := 0
	for y := 1; y < len(lines); y++ {
		nextBeams := []int{}
		for _, x := range beams {
			newPos := string(lines[y][x])
			if newPos != splitChar {
				nextBeams = mergeBeam(nextBeams, x)
				continue
			}
			counter += 1
			new := [2]int{x - 1, x + 1}
			for _, newX := range new {
				if newX < 0 || newX > maxX {
					continue
				}
				nextBeams = mergeBeam(nextBeams, newX)
			}
		}
		beams = nextBeams
	}
	fmt.Printf("%d\n", counter)
}
