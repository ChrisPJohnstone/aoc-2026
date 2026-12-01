package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func maxJoltage(battery []string) (int, error) {
	lenBattery := len(battery)
	one := 0
	two := 0
	for i, n := range battery {
		val, err := strconv.Atoi(n)
		if err != nil {
			return 0, err
		}
		if val > one && i != lenBattery-1 {
			two = 0
			one = val
			continue
		}
		if val > two {
			two = val
			continue
		}
	}
	return one*10 + two, nil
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
	batteries, err := readData(os.Args[1])
	if err != nil {
		panic(err)
	}
	counter := 0
	for _, battery := range batteries {
		n, err := maxJoltage(strings.Split(battery, ""))
		if err != nil {
			panic(err)
		}
		counter += n
	}
	fmt.Printf("%d\n", counter)
}
