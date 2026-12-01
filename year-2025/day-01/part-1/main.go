package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

func newPos(pos int, move string) (int, error) {
	dist, err := strconv.Atoi(move[1:])
	if err != nil {
		return pos, err
	}
	switch string(move[0]) {
	case "L":
		new := pos - dist
		for new < minPos {
			new += maxPos + 1
		}
		return new, nil
	case "R":
		new := pos + dist
		for new > maxPos {
			new -= maxPos + 1
		}
		return new, nil
	default:
		return pos, fmt.Errorf("unable to parse direction: %s", move)
	}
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
	moves, err := readData(os.Args[1])
	if err != nil {
		panic(err)
	}
	counter := 0
	pos := startPos
	for _, move := range moves {
		pos, err = newPos(pos, move)
		if err != nil {
			panic(err)
		}
		if pos == 0 {
			counter++
		}
	}
	fmt.Printf("%d\n", counter)
}
