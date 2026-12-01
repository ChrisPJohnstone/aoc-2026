package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

type state struct {
	pos     int
	counter int
}

func (s *state) move(move string) error {
	dist, err := strconv.Atoi(move[1:])
	if err != nil {
		return err
	}
	switch string(move[0]) {
	case "L":
		// Prevent moving left from 0 being double counted
		if s.pos == 0 {
			s.counter--
		}
		s.pos -= dist
		for s.pos < minPos {
			s.pos += maxPos + 1
			s.counter++
		}
		if s.pos == 0 {
			s.counter++
		}
	case "R":
		s.pos += dist
		for s.pos > maxPos {
			s.pos -= maxPos + 1
			s.counter++
		}
	default:
		return fmt.Errorf("unable to parse direction: %s", move)
	}
	return nil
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
	moves, err := readData(os.Args[1])
	if err != nil {
		panic(err)
	}
	s := state{pos: startPos, counter: 0}
	for _, move := range moves {
		err := s.move(move)
		if err != nil {
			panic(err)
		}
	}
	fmt.Printf("%d\n", s.counter)
}
