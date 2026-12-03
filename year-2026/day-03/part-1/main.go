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

const treeChar = "#"

func countSquares(trees []pos, maxX int, maxY int, tree *pos) int {
	/* Only checks for squares right & down to prevent duplicates. Given grid
	##
	##
	You would get a square from {0 0} but not any others
	*/
	maxDist := min(maxX-tree.x, maxY-tree.y)
	counter := 0
	for d := 1; d <= maxDist; d++ {
		corners := []pos{
			{x: tree.x, y: tree.y + d},
			{x: tree.x + d, y: tree.y},
			{x: tree.x + d, y: tree.y + d},
		}
		exists := true
		for _, corner := range corners {
			if !slices.Contains(trees, corner) {
				exists = false
				break
			}
		}
		if exists {
			counter += 1
		}
	}
	return counter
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
	forest, err := readData(os.Args[1])
	if err != nil {
		panic(err)
	}
	maxX := len(forest)
	maxY := len(forest[0])
	trees := []pos{}
	for y, line := range forest {
		for x, char := range line {
			if char != treeChar {
				continue
			}
			trees = append(trees, pos{x: x, y: y})
		}
	}
	counter := 0
	for _, tree := range trees {
		counter += countSquares(trees, maxX, maxY, &tree)
	}
	fmt.Printf("%d\n", counter)
}
