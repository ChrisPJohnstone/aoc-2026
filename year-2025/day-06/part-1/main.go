package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type problemCfg struct {
	operator string
	startCol int
}

func parseNumbers(lines []string, startCol int, endCol int) ([]int, error) {
	numbers := []int{}
	for _, line := range lines {
		var numStr string
		if endCol != 0 {
			numStr = line[startCol:endCol]
		} else {
			numStr = line[startCol:]
		}
		num, err := strconv.Atoi(strings.ReplaceAll(numStr, " ", ""))
		if err != nil {
			return nil, err
		}
		numbers = append(numbers, num)
	}
	return numbers, nil
}

func calc(operator string, numbers *[]int) (int, error) {
	switch operator {
	case "+":
		counter := 0
		for _, n := range *numbers {
			counter += n
		}
		return counter, nil
	case "*":
		counter := 1
		for _, n := range *numbers {
			counter *= n
		}
		return counter, nil
	default:
		return 0, fmt.Errorf("unable to parse operator '%s'", operator)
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
	lines, err := readData(os.Args[1])
	if err != nil {
		panic(err)
	}
	nLines := len(lines)
	problems := []problemCfg{}
	for i, char := range strings.Split(lines[nLines-1], "") {
		if char == " " {
			continue
		}
		problems = append(problems, problemCfg{operator: char, startCol: i})
	}
	counter := 0
	var endCol int
	for i, problem := range problems {
		if i != len(problems)-1 {
			endCol = problems[i+1].startCol - 1
		} else {
			endCol = 0
		}
		numbers, err := parseNumbers(lines[:nLines-1], problem.startCol, endCol)
		if err != nil {
			panic(err)
		}
		ans, err := calc(problem.operator, &numbers)
		if err != nil {
			panic(err)
		}
		counter += ans
	}
	fmt.Printf("%d\n", counter)
}
