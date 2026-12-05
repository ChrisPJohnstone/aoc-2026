package main

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

func applyButton(start int, button string) (int, error) {
	startStr := strconv.Itoa(start)
	if len(button) == 1 {
		if start == 0 {
			return strconv.Atoi(button)
		}
		return strconv.Atoi(startStr + button)
	}
	switch string(button[0]) {
	case btnMultiply:
		buttonVal, err := strconv.Atoi(button[1:])
		if err != nil {
			return 0, err
		}
		return start * buttonVal, nil
	case btnDvide:
		buttonVal, err := strconv.Atoi(button[1:])
		if err != nil {
			return 0, err
		}
		return start / buttonVal, nil

	case btnBack:
		if len(startStr) == 1 {
			return 0, nil
		}
		return strconv.Atoi(startStr[:len(startStr)-1])
	case btnOct:
		return getOctal(start)
	}
	replacePattern := regexp.MustCompile(`(\d+)->(\d+)`)
	matches := replacePattern.FindStringSubmatch(button)
	if len(matches) == 3 {
		output := strings.ReplaceAll(startStr, matches[1], matches[2])
		return strconv.Atoi(output)
	}
	return 0, fmt.Errorf("couldn't parse button %s", button)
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
	buttons, err := readData(os.Args[1])
	if err != nil {
		panic(err)
	}
	uniqNums := []int{}
	queue := []int{startFrom}
	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		for _, button := range buttons {
			result, err := applyButton(curr, button)
			if err != nil {
				panic(err)
			}
			if result > 9999 {
				continue
			}
			if slices.Contains(uniqNums, result) {
				continue
			}
			queue = append(queue, result)
			uniqNums = append(uniqNums, result)
		}
	}
	counter := 0
	for _, num := range uniqNums {
		counter += num
	}
	fmt.Printf("%d\n", counter)
}
