package main

import (
	"errors"
	"fmt"
	"os"
)

func main() {
	switch len(os.Args) {
	case 1:
		err := errors.New("No argument provided")
		panic(err)
	case 2:
	default:
		err := errors.New("Multiple arguments provided, only one supported")
		panic(err)
	}
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}
	fmt.Printf("%s", string(data))
}
