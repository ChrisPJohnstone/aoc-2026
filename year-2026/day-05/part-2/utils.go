package main

import (
	"bufio"
	"os"
	"strconv"
)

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
