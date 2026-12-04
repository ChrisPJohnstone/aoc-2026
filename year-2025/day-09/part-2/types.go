package main

type pos struct {
	x int
	y int
}

type edge struct {
	x1   int
	y1   int
	x2   int
	y2   int
	minX int
	maxX int
	minY int
	maxY int
}

type rectangle struct {
	minX int
	minY int
	maxX int
	maxY int
}
