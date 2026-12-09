// failed solution, it uses bruteforce which will obviously never find the right solution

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

type coord struct {
	x, y int
}

func dfs(grid [][]rune) bool {
	for y := range grid {
		for x := range grid[y] {
			if grid[y][x] != '.' {
				continue
			}

			variants := map[rune]func(int, int, [][]rune) bool{
				'|': canPlacePipe,
				'-': canPlaceMinus,
				'F': canPlaceF,
				'7': canPlace7,
				'L': canPlaceL,
				'J': canPlaceJ,
			}

			count := 0
			for r, f := range variants {
				if f(x, y, grid) {
					grid[y][x] = r
					if dfs(grid) {
						return true
					}

					count++
					grid[y][x] = '.'
				}
			}

			if count == 0 {
				return false
			}
		}
	}

	ds := map[rune][2]coord{
		'|': [2]coord{{0, 1}, {0, -1}},
		'-': [2]coord{{1, 0}, {-1, 0}},
		'F': [2]coord{{1, 0}, {0, 1}},
		'7': [2]coord{{-1, 0}, {0, 1}},
		'L': [2]coord{{0, -1}, {1, 0}},
		'J': [2]coord{{-1, 0}, {0, -1}},
	}

	start := coord{}
	current := coord{}
	latest := coord{0, 1}

	currentSteps := 0
	neededSteps := len(grid) * len(grid[0])

	for start != current || currentSteps == 0 {
		if grid[current.y][current.x] == '.' {
			return false
		}

		d := ds[grid[current.y][current.x]]
		if possible := (coord{current.x + d[0].x, current.y + d[0].y}); possible != latest {
			latest = current
			current = possible
		} else {
			latest = current
			current = coord{current.x + d[1].x, current.y + d[1].y}
		}

		currentSteps++
	}

	fmt.Println(grid)
	return neededSteps == currentSteps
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

	dfs(grid)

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
			fmt.Printf("%c", grid[y][x])
			total += times[grid[y][x]] * (1 + y + x*1000)
		}
		fmt.Println()
	}

	fmt.Println(total)
}
