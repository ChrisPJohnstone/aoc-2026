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
	/*
		Only checks for tree right & diagonally* down to prevent duplicates.
		*Going directly down gives duplicates on "straight" squares
		Treats the base tree as top left & matched tree as top left.

		Given grid
		.#...
		....#
		.....
		#....
		...#.
		You would only get a square from {1 0} to {4 1}
	*/
	counter := 0
	for distX := range maxX - tree.x {
		for distY := 1; distY < maxY-tree.y; distY++ {
			tr := pos{x: tree.x + distX, y: tree.y + distY}
			if !slices.Contains(trees, tr) {
				continue
			}
			br := pos{x: tr.x - distY, y: tr.y + distX}
			if !slices.Contains(trees, br) {
				continue
			}
			bl := pos{x: br.x - distX, y: br.y - distY}
			if !slices.Contains(trees, bl) {
				continue
			}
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
