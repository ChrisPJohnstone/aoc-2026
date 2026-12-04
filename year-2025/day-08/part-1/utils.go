package main

import (
	"bufio"
	"math"
	"os"
	"strconv"
	"strings"
)

type pos struct {
	x int
	y int
	z int
}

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
	z, err := strconv.Atoi(parts[2])
	if err != nil {
		return pos{}, err
	}
	return pos{x: x, y: y, z: z}, nil
}

func euclideanDistance(p pos, q pos) float64 {
	x := math.Pow(float64(p.x-q.x), 2)
	y := math.Pow(float64(p.y-q.y), 2)
	z := math.Pow(float64(p.z-q.z), 2)
	return math.Sqrt(x + y + z)
}

func readData(filepath string) ([]string, error) {
	fd, err := os.Open(filepath)
	if err != nil {
		return nil, err
	}
	scanner := bufio.NewScanner(fd)
	scanner.Split(bufio.ScanLines)
	var data []string
	for scanner.Scan() {
		data = append(data, scanner.Text())
	}
	return data, scanner.Err()
}
