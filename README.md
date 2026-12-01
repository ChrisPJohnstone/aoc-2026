# Advent Of Code

My solutions for [Advent Of Code](https://adventofcode.com/) in [Go](https://go.dev/)

- A seperate dir for each day & part `year-nnnn/day-nn/part-n` e.g [year-2026/day-01/part-1](./year-2026/day-01/part-1/)
- [day-00](./day-00/) Is just a template for me to copy when starting new days
- Each day will have a [Makefile](./Makefile) for compling the binary
- The binary will take a file with problem data as a positional arg
- Example usage
  ```sh
  cd year=2026/day-01/part-1
  make
  ./aoc example.txt
  ```
