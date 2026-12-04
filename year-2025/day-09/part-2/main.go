package main

import (
	"errors"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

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

func edgeFromPoints(p pos, q pos) edge {
	return edge{
		x1:   p.x,
		y1:   p.y,
		x2:   q.x,
		y2:   q.y,
		minX: min(p.x, q.x),
		minY: min(p.y, q.y),
		maxX: max(p.x, q.x),
		maxY: max(p.y, q.y),
	}
}

func rectangleFromCorners(p pos, q pos) rectangle {
	return rectangle{
		minX: min(p.x, q.x),
		minY: min(p.y, q.y),
		maxX: max(p.x, q.x),
		maxY: max(p.y, q.y),
	}
}

func isScanlineInside(edges []edge, y int, minX int, maxX int) bool {
	intersections := []int{}
	intervals := [][2]int{}
	for _, e := range edges {
		if e.x1 == e.x2 && y >= e.minY && y < e.maxY {
			intersections = append(intersections, e.x1)
		}
		if e.y1 == e.y2 && e.y1 == y {
			intervals = append(intervals, [2]int{e.minX, e.maxX})
		}
	}
	sort.Ints(intersections)
	for i := 0; i+1 < len(intersections); i += 2 {
		intervals = append(intervals, [2]int{
			intersections[i],
			intersections[i+1],
		})
	}
	sort.Slice(intervals, func(i, j int) bool {
		return intervals[i][0] < intervals[j][1]
	})
	coveredUntil := minX - 1
	for _, interval := range intervals {
		if interval[1] < minX {
			continue
		}
		if interval[0] > coveredUntil+1 {
			return false
		}
		coveredUntil = max(coveredUntil, interval[1])
		if coveredUntil >= maxX {
			return true
		}
	}
	return false
}

func isRectangleValid(edges []edge, r rectangle) bool {
	ys := []int{r.minY, r.maxY}
	for _, e := range edges {
		if e.minY >= r.minY && e.minY <= r.maxY {
			ys = append(ys, e.minY)
		}

		if e.maxY >= r.minY && e.maxY <= r.maxY {
			ys = append(ys, e.maxY)
		}
	}
	sort.Ints(ys)
	uniqueYs := []int{}
	for _, y := range ys {
		if len(uniqueYs) == 0 || uniqueYs[len(uniqueYs)-1] != y {
			uniqueYs = append(uniqueYs, y)
		}
	}
	for i, y := range uniqueYs {
		if !isScanlineInside(edges, y, r.minX, r.maxX) {
			return false
		}
		if i+1 < len(uniqueYs) && uniqueYs[i+1]-y > 1 {
			if !isScanlineInside(edges, y+1, r.minX, r.maxX) {
				return false
			}
		}
	}
	return true
}

func rectangleArea(r rectangle) int {
	xd := r.maxX - r.minX + 1
	yd := r.maxY - r.minY + 1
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
	nTiles := len(tiles)
	edges := []edge{edgeFromPoints(tiles[nTiles-1], tiles[0])}
	for i := 0; i < len(tiles)-1; i++ {
		p := tiles[i]
		q := tiles[i+1]
		edges = append(edges, edgeFromPoints(p, q))
	}
	largestArea := 0
	for i := range tiles {
		for j := i + 1; j < len(tiles); j++ {
			r := rectangleFromCorners(tiles[i], tiles[j])
			if !isRectangleValid(edges, r) {
				continue
			}
			area := rectangleArea(r)
			if area > largestArea {
				largestArea = area
			}
		}
	}
	fmt.Printf("%d\n", largestArea)
}
