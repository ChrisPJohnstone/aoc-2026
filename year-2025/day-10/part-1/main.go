package main

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

const lightOnChar = "#"

type machine struct {
	nLights    int
	trgtLights []bool
	buttons    [][]int
}

func machineFromString(s string) (*machine, error) {
	m := &machine{
		nLights:    strings.Index(s, "]") - 1,
		trgtLights: []bool{},
		buttons:    [][]int{},
	}
	for char := range strings.SplitSeq(s[1:m.nLights+1], "") {
		state := false
		if char == lightOnChar {
			state = true
		}
		m.trgtLights = append(m.trgtLights, state)
	}
	s = s[m.nLights+3:]
	for string(s[0]) != "{" {
		endIdx := strings.Index(s, ")")
		button := []int{}
		for numStr := range strings.SplitSeq(s[1:endIdx], ",") {
			num, err := strconv.Atoi(numStr)
			if err != nil {
				return m, err
			}
			button = append(button, num)
		}
		s = s[endIdx+2:]
		m.buttons = append(m.buttons, button)
	}
	return m, nil
}

func nPresses(m *machine) int {
	queue := [][]bool{make([]bool, m.nLights)}
	counter := 0
	for {
		counter++
		lenQueue := len(queue)
		for i := range lenQueue {
			curr := queue[i]
			for _, button := range m.buttons {
				new := make([]bool, m.nLights)
				copy(new, curr)
				for _, lightIdx := range button {
					new[lightIdx] = !new[lightIdx]
				}
				if slices.Equal(new, m.trgtLights) {
					return counter
				}
				queue = append(queue, new)
			}
		}
		queue = queue[lenQueue:]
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
	machines, err := readData(os.Args[1])
	if err != nil {
		panic(err)
	}
	counter := 0
	for _, line := range machines {
		m, err := machineFromString(line)
		if err != nil {
			panic(err)
		}
		counter += nPresses(m)
	}
	fmt.Printf("%d\n", counter)
}
