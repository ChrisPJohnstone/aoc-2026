package main

import (
	"errors"
	"fmt"
	"os"
	"slices"
)

type pos struct {
	x int
	y int
}

func canAccess(papers *[]pos, paper *pos) bool {
	nAdjacent := 0
	rel := []int{-1, 0, 1}
	for _, relX := range rel {
		for _, relY := range rel {
			if relX == 0 && relY == 0 {
				continue
			}
			new := pos{x: paper.x + relX, y: paper.y + relY}
			if slices.Contains(*papers, new) {
				nAdjacent += 1
			}
		}
	}
	return nAdjacent <= maxAdjacent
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
	grid, err := readData(os.Args[1])
	if err != nil {
		panic(err)
	}
	papers := []pos{}
	for x, space := range grid {
		for y, char := range space {
			if char != paperChar {
				continue
			}
			papers = append(papers, pos{x, y})
		}
	}
	counter := 0
	for _, paper := range papers {
		if canAccess(&papers, &paper) {
			counter += 1
		}
	}
	fmt.Printf("%d\n", counter)
}
