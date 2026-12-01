package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const lenOutput = 12

func maxJoltage(battery []string) (int, error) {
	output := []string{}
	for len(battery) > 0 {
		for len(output) < lenOutput {
			output = append(output, "0")
		}
		currStr := battery[0]
		curr, err := strconv.Atoi(currStr)
		if err != nil {
			return 0, err
		}
		battery = battery[1:]
		checkFrom := max(0, lenOutput-len(battery)-1)
		for i, valStr := range output[checkFrom:] {
			val, err := strconv.Atoi(valStr)
			if err != nil {
				return 0, err
			}
			if curr <= val {
				continue
			}
			pos := i + checkFrom
			output = append(output[:pos], currStr)
			break
		}
	}
	return strconv.Atoi(strings.Join(output, ""))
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
