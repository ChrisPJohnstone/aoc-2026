package main

import (
	"bufio"
	"os"
	"strings"
)

func splitFuncComma(data []byte, atEOF bool) (
	advance int,
	token []byte,
	err error,
) {
	if atEOF && len(data) == 0 {
		return 0, nil, nil
	}
	if i := strings.Index(string(data), ","); i >= 0 {
		return i + 1, data[0:i], nil
	}
	if atEOF {
		return len(data), data, nil
	}
	return
}

func readData(filepath string) ([]string, error) {
	fd, err := os.Open(filepath)
	if err != nil {
		return nil, err
	}
	scanner := bufio.NewScanner(fd)
	scanner.Split(splitFuncComma)
	var data []string
	for scanner.Scan() {
		data = append(data, scanner.Text())
	}
	return data, scanner.Err()
}
