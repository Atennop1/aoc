// failed solution, it uses bruteforce which will obviously never find the right solution
// it solves everything fine for amount of robots less than 7-8

package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strings"
)

type pair struct {
	x int
	y int
}

type state struct {
	xs    []int
	ys    []int
	steps int
}

func main() {
	f, err := os.ReadFile("input.txt")
	if err != nil {
		os.Exit(-1)
	}

	blocks := make([][]string, 0)
	for i, block := range strings.Split(strings.TrimSpace(string(f)), "\n\n") {
		blocks = append(blocks, make([]string, 0))
		for line := range strings.SplitSeq(block, "\n") {
			blocks[i] = append(blocks[i], strings.TrimSpace(line))
		}
	}

	total := 1
	for i := range blocks {
		robots := state{}
		for range strings.Count(blocks[i][1], "@") {
			robots.xs = append(robots.xs, strings.Index(blocks[i][1], "@"))
			robots.ys = append(robots.ys, 1)

			blocks[i][1] = strings.Replace(blocks[i][1], "@", ".", 1)
		}

		seen := make(map[[2][16]int]bool, 0)
		queue := []state{robots}
		for len(queue) > 0 {
			current := queue[0]
			queue = queue[1:]

			pairs := []pair{}
			for j := range len(current.xs) {
				pairs = append(pairs, pair{current.xs[j], current.ys[j]})
			}

			slices.SortFunc(pairs, func(a, b pair) int {
				return cmp.Or(
					cmp.Compare(a.x, b.x),
					cmp.Compare(a.y, b.y),
				)
			})

			currentXs := [16]int{}
			currentYs := [16]int{}
			for j := range len(pairs) {
				currentXs[j] = pairs[j].x
				currentYs[j] = pairs[j].y
			}

			key := [2][16]int{currentXs, currentYs}
			if seen[key] {
				continue
			}
			seen[key] = true

			placed := 0
			for j := range len(current.xs) {
				if blocks[i][current.ys[j]][current.xs[j]] == 'S' {
					placed++
				}
			}

			if placed == len(current.xs) {
				total *= current.steps
				break
			}

			ds := [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
			for _, d := range ds {
				xs := make([]int, 0, len(current.xs))
				ys := make([]int, 0, len(current.ys))

				for j := range len(current.xs) {
					if tile := blocks[i][current.ys[j]+d[1]][current.xs[j]+d[0]]; tile == '.' || tile == 'S' {
						xs = append(xs, current.xs[j]+d[0])
						ys = append(ys, current.ys[j]+d[1])
						continue
					}

					xs = append(xs, current.xs[j])
					ys = append(ys, current.ys[j])
				}

				queue = append(queue, state{xs, ys, current.steps + 1})
			}
		}
	}

	fmt.Println(total)
}
