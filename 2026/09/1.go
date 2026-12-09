package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
)

func canPlacePipe(x, y int, grid [][]rune) bool {
	return y-1 >= 0 && y+1 < len(grid) &&
		!slices.Contains([]rune{'#', '-', 'L', 'J'}, grid[y-1][x]) &&
		!slices.Contains([]rune{'#', '-', 'F', '7'}, grid[y+1][x]) &&
		(x == 0 || !slices.Contains([]rune{'-', 'F', 'L'}, grid[y][x-1])) &&
		(x+1 == len(grid[0]) || !slices.Contains([]rune{'-', '7', 'J'}, grid[y][x+1]))
}

func canPlaceMinus(x, y int, grid [][]rune) bool {
	return x-1 >= 0 && x+1 < len(grid[0]) &&
		!slices.Contains([]rune{'#', '|', '7', 'J'}, grid[y][x-1]) &&
		!slices.Contains([]rune{'#', '|', 'F', 'L'}, grid[y][x+1]) &&
		(y == 0 || !slices.Contains([]rune{'|', 'F', '7'}, grid[y-1][x])) &&
		(y+1 == len(grid) || !slices.Contains([]rune{'|', 'L', 'J'}, grid[y+1][x]))
}

func canPlaceF(x, y int, grid [][]rune) bool {
	return x+1 < len(grid[0]) && y+1 < len(grid) &&
		!slices.Contains([]rune{'#', '|', 'F', 'L'}, grid[y][x+1]) &&
		!slices.Contains([]rune{'#', '-', '7', 'F'}, grid[y+1][x]) &&
		(x == 0 || !slices.Contains([]rune{'-', 'F', 'L'}, grid[y][x-1])) &&
		(y == 0 || !slices.Contains([]rune{'|', 'F', '7'}, grid[y-1][x]))
}

func canPlace7(x, y int, grid [][]rune) bool {
	return x-1 >= 0 && y+1 < len(grid) &&
		!slices.Contains([]rune{'#', '|', '7', 'J'}, grid[y][x-1]) &&
		!slices.Contains([]rune{'#', '-', 'F', '7'}, grid[y+1][x]) &&
		(x+1 == len(grid[0]) || !slices.Contains([]rune{'-', '7', 'J'}, grid[y][x+1])) &&
		(y == 0 || !slices.Contains([]rune{'|', 'F', '7'}, grid[y-1][x]))
}

func canPlaceL(x, y int, grid [][]rune) bool {
	return x+1 < len(grid[0]) && y-1 >= 0 &&
		!slices.Contains([]rune{'#', '|', 'F', 'L'}, grid[y][x+1]) &&
		!slices.Contains([]rune{'#', '-', 'L', 'J'}, grid[y-1][x]) &&
		(x == 0 || !slices.Contains([]rune{'-', 'F', 'L'}, grid[y][x-1])) &&
		(y+1 == len(grid) || !slices.Contains([]rune{'|', 'L', 'J'}, grid[y+1][x]))
}

func canPlaceJ(x, y int, grid [][]rune) bool {
	return x-1 >= 0 && y-1 >= 0 &&
		!slices.Contains([]rune{'#', '|', '7', 'J'}, grid[y][x-1]) &&
		!slices.Contains([]rune{'#', '-', 'J', 'L'}, grid[y-1][x]) &&
		(x+1 == len(grid[0]) || !slices.Contains([]rune{'-', '7', 'J'}, grid[y][x+1])) &&
		(y+1 == len(grid) || !slices.Contains([]rune{'|', 'L', 'J'}, grid[y+1][x]))
}

func main() {
	f, err := os.Open("input.txt")
	if err != nil {
		os.Exit(-1)
	}
	defer f.Close()

	grid := make([][]rune, 0)
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		grid = append(grid, []rune{})
		for _, r := range scanner.Text() {
			grid[len(grid)-1] = append(grid[len(grid)-1], r)
		}
	}

	if scanner.Err() != nil {
		os.Exit(-1)
	}

	for {
		switched := 0
		for y := range grid {
			for x := range grid[y] {
				if grid[y][x] != '.' {
					continue
				}

				variants := []bool{
					canPlacePipe(x, y, grid),
					canPlaceMinus(x, y, grid),
					canPlaceF(x, y, grid),
					canPlace7(x, y, grid),
					canPlaceL(x, y, grid),
					canPlaceJ(x, y, grid),
				}

				count := 0
				for _, variant := range variants {
					if variant {
						count++
					}
				}

				if count != 1 {
					fmt.Println("ambiguity")
					continue
				}

				switch {
				case canPlacePipe(x, y, grid):
					grid[y][x] = '|'
					switched++
				case canPlaceMinus(x, y, grid):
					grid[y][x] = '-'
					switched++
				case canPlaceF(x, y, grid):
					grid[y][x] = 'F'
					switched++
				case canPlace7(x, y, grid):
					grid[y][x] = '7'
					switched++
				case canPlaceL(x, y, grid):
					grid[y][x] = 'L'
					switched++
				case canPlaceJ(x, y, grid):
					grid[y][x] = 'J'
					switched++
				}
			}
		}

		if switched == 0 {
			break
		}
	}

	times := map[rune]int{
		'|': 2,
		'-': 3,
		'F': 5,
		'7': 7,
		'L': 11,
		'J': 13,
	}

	total := 0
	for y := range grid {
		for x := range grid[y] {
			total += times[grid[y][x]] * (1 + y + x*1000)
		}
	}

	fmt.Println(total)
}
