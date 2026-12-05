package main

import (
	"bufio"
	"os"
	"strconv"
)

func combos(s []string, n int) [][]int {
	// I should have hardcoded instead of making this func. Not worth
	// It's not just combos of len 3 WORTH
	lenSlice := len(s)
	nCombos := 1
	for range n {
		nCombos *= lenSlice
	}
	combo := make([]int, n)
	output := [][]int{}
	for range nCombos {
		copyCombo := make([]int, n)
		copy(copyCombo, combo)
		output = append(output, copyCombo)
		for i := n - 1; i >= 0; i-- {
			combo[i] += 1
			if combo[i] < lenSlice {
				break
			}
			combo[i] = 0
		}
	}
	return output
}

func getOctal(n int) (int, error) {
	outputStr := ""
	for {
		if n < 8 {
			outputStr = strconv.Itoa(n) + outputStr
			break
		}
		quotient := n / 8
		remainder := n % 8
		outputStr = strconv.Itoa(remainder) + outputStr
		n = quotient
	}
	return strconv.Atoi(outputStr)
}

func readData(filepath string) ([]string, error) {
	fd, err := os.Open(filepath)
	if err != nil {
		return nil, err
	}
	scanner := bufio.NewScanner(fd)
	scanner.Split(bufio.ScanWords)
	var data []string
	for scanner.Scan() {
		button := scanner.Text()
		data = append(data, button[1:len(button)-1])
	}
	return data, scanner.Err()
}
