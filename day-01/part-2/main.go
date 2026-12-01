package main

import (
	"errors"
	"fmt"
	"os"
	"sort"
)

func main() {
	switch len(os.Args) {
	case 1:
		err := errors.New("No argument provided")
		panic(err)
	case 2:
	default:
		err := errors.New("Multiple arguments provided, only one supported")
		panic(err)
	}
	data, err := readData(os.Args[1])
	if err != nil {
		panic(err)
	}
	instances, err := countInstances(data)
	if err != nil {
		panic(err)
	}
	sorted := make([]int, 0, len(instances))
	for key := range instances {
		sorted = append(sorted, key)
	}
	sort.Slice(sorted, func(i int, j int) bool {
		return instances[sorted[i]] < instances[sorted[j]]
	})
	output := sorted[0] * sorted[1] * sorted[2]
	fmt.Printf("%d\n", output)
}
