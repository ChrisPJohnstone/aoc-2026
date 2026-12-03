package main

import "os"

func readData(filepath string) (string, error) {
	data, err := os.ReadFile(filepath)
	return string(data), err
}
