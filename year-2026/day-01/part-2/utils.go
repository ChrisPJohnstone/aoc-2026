package main

import (
	"bufio"
	"os"
	"strconv"
)

func readData(filepath string) ([]int, error) {
	fd, err := os.Open(filepath)
	if err != nil {
		return nil, err
	}
	scanner := bufio.NewScanner(fd)
	scanner.Split(bufio.ScanWords)
	var data []int
	for scanner.Scan() {
		n, err := strconv.Atoi(scanner.Text())
		if err != nil {
			return data, err
		}
		data = append(data, n)
	}
	return data, scanner.Err()
}

func countInstances(data []int) (map[int]int, error) {
	output := make(map[int]int)
	for _, n := range data {
		count, isPresent := output[n]
		if isPresent {
			output[n] = count + 1
		} else {
			output[n] = 1
		}
	}
	return output, nil
}
