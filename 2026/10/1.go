package main

import (
	"fmt"
	"os"
	"strings"
)

type position struct {
	x     int
	y     int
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

	grandTotal := 1
	for i := range blocks {
		blockTotal := 0
		for range strings.Count(blocks[i][1], "@") {
			robot := strings.Index(blocks[i][1], "@")
			blocks[i][1] = strings.Replace(blocks[i][1], "@", "X", 1)

			seen := make(map[[2]int]bool, 0)
			queue := []position{{robot , 1, 0}}
			for len(queue) > 0 {
				current := queue[0]
				queue = queue[1:]

				if seen[[2]int{current.x, current.y}] {
					continue
				}
				seen[[2]int{current.x, current.y}] = true

				ds := [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
				for _, d := range ds {
					if blocks[i][current.y+d[1]][current.x+d[0]] == 'S' {
						blockTotal += current.steps + 1
						goto end
					}

					if blocks[i][current.y+d[1]][current.x+d[0]] == '.' {
						queue = append(queue, position{current.x + d[0], current.y + d[1], current.steps + 1})
					}
				}
			}

		end:
		}

		grandTotal *= blockTotal
	}

	fmt.Println(grandTotal)
}
