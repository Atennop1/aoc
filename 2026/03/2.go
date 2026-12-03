package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
)

func main() {
	f, err := os.Open("input.txt")
	if err != nil {
		os.Exit(-1)
	}
	defer f.Close()

	size := 0
	grid := make(map[int][]int)

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		if scanner.Err() != nil {
			os.Exit(-1)
		}

		size++
		for i, c := range scanner.Text() {
			if c == '#' {
				grid[i] = append(grid[i], size-1)
			}
		}
	}

	result := 0
	for i := range size {
		if grid[i] == nil {
			continue
		}

		for j := range len(grid[i]) {
			for k := i; k < size; k++ {
				for l := range len(grid[k]) {
					diffX := k - i
					diffY := grid[i][j] - grid[k][l]
					if diffX < 0 || diffY <= 0 || grid[i][j]+diffX >= size || k+diffY >= size {
						continue
					}

					if slices.Contains(grid[i+diffY], grid[i][j]+diffX) && slices.Contains(grid[k+diffY], grid[k][l]+diffX) {
						result++
					}
				}
			}
		}
	}

	fmt.Println(result)
}
