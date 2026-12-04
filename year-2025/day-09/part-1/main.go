package main

import (
	"errors"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

type pos struct {
	x int
	y int
}

const delimChar = ","

func posFromStr(s string) (pos, error) {
	parts := strings.Split(s, delimChar)
	x, err := strconv.Atoi(parts[0])
	if err != nil {
		return pos{}, err
	}
	y, err := strconv.Atoi(parts[1])
	if err != nil {
		return pos{}, err
	}
	return pos{x: x, y: y}, nil
}

func rectangleArea(p pos, q pos) int {
	xd := int(math.Abs(float64(p.x-q.x))) + 1
	yd := int(math.Abs(float64(p.y-q.y))) + 1
	return xd * yd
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
	input, err := readData(os.Args[1])
	if err != nil {
		panic(err)
	}
	tiles := []pos{}
	for _, tile := range input {
		tilePos, err := posFromStr(tile)
		if err != nil {
			panic(err)
		}
		tiles = append(tiles, tilePos)
	}
	largestArea := 0
	for i := range tiles {
		for j := i + 1; j < len(tiles); j++ {
			area := rectangleArea(tiles[i], tiles[j])
			if area > largestArea {
				largestArea = area
			}
		}
	}
	fmt.Printf("%d\n", largestArea)
}
