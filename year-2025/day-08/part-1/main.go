package main

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"sort"
)

func merge(circuits [][]pos, pair [2]pos) [][]pos {
	o := circuits
	box1 := pair[0]
	box2 := pair[1]
	box1CircuitIdx := -1
	box2CircuitIdx := -1
	for i, circuit := range circuits {
		if slices.Contains(circuit, box1) {
			box1CircuitIdx = i
		}
		if slices.Contains(circuit, box2) {
			box2CircuitIdx = i
		}
	}
	hasb1Circuit := box1CircuitIdx >= 0
	hasb2Circuit := box2CircuitIdx >= 0
	if hasb1Circuit && hasb2Circuit {
		if box1CircuitIdx == box2CircuitIdx {
			return o
		}
		o[box1CircuitIdx] = slices.Concat(o[box1CircuitIdx], o[box2CircuitIdx])
		// Remove circuit 2
		o = slices.Concat(o[:box2CircuitIdx], o[box2CircuitIdx+1:])
		return o
	}
	if hasb1Circuit {
		o[box1CircuitIdx] = append(o[box1CircuitIdx], box2)
		return o
	}
	if hasb2Circuit {
		o[box2CircuitIdx] = append(o[box2CircuitIdx], box1)
		return o
	}
	return append(o, []pos{box1, box2})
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
	boxesRaw, err := readData(os.Args[1])
	if err != nil {
		panic(err)
	}
	boxes := []pos{}
	for _, box := range boxesRaw {
		boxPos, err := posFromStr(box)
		if err != nil {
			panic(err)
		}
		boxes = append(boxes, boxPos)
	}
	distances := map[float64][2]pos{}
	for i := range boxes {
		for j := i + 1; j < len(boxes); j++ {
			p := boxes[i]
			q := boxes[j]
			dist := euclideanDistance(p, q)
			distances[dist] = [2]pos{boxes[i], boxes[j]}
		}
	}
	sortedDistances := slices.Sorted(maps.Keys(distances))
	circuits := [][]pos{}
	for i := range maxPairs {
		dist := sortedDistances[i]
		pair := distances[dist]
		circuits = merge(circuits, pair)
	}
	lengths := []int{}
	for _, circuit := range circuits {
		lengths = append(lengths, len(circuit))
	}
	sort.Sort(sort.Reverse(sort.IntSlice(lengths)))
	counter := lengths[0] * lengths[1] * lengths[2]
	fmt.Printf("%d\n", counter)
}
