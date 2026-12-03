package main

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

type pos struct {
	x int
	y int
}

type config struct {
	manifold  [][]string
	maxX      int
	maxY      int
	pathCache map[pos]int
}

func nPaths(cfg *config, p pos) int {
	if p.y == cfg.maxY {
		return 1
	}
	var paths int
	paths, isCached := cfg.pathCache[p]
	if isCached {
		return paths
	}
	nextP := pos{x: p.x, y: p.y + 1}
	if cfg.manifold[nextP.y][p.x] != splitChar {
		paths = nPaths(cfg, nextP)
		cfg.pathCache[nextP] = paths
		return paths
	}
	if p.x > 0 {
		paths += nPaths(cfg, pos{x: p.x - 1, y: p.y + 1})
	}
	if p.x < cfg.maxX {
		paths += nPaths(cfg, pos{x: p.x + 1, y: p.y + 1})
	}
	return paths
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
	cfg := &config{
		manifold:  [][]string{},
		maxX:      len(lines[0]) - 1,
		maxY:      len(lines) - 1,
		pathCache: map[pos]int{},
	}
	for _, line := range lines {
		cfg.manifold = append(cfg.manifold, strings.Split(line, ""))
	}
	startPos := pos{x: strings.Index(lines[0], startChar), y: 0}
	fmt.Printf("%d\n", nPaths(cfg, startPos))
	fmt.Printf("%v\n", cfg.pathCache)
}
