package main

import (
	"fmt"
	"os"
	"strings"
)

var positions = map[rune]int{
	'r': 1,
	'o': 2,
	'y': 3,
	'g': 4,
	'b': 5,
	'v': 6,
}

func main() {
	f, err := os.ReadFile("input.txt")
	if err != nil {
		os.Exit(-1)
	}

	total := 0
	current := 'r'
	for _, waypoint := range strings.TrimSpace(string(f)) {
		if positions[current] >= positions[waypoint] {
			total += positions[waypoint] + (6 - positions[current])
			current = waypoint
			continue
		}

		total += positions[waypoint] - positions[current]
		current = waypoint
	}

	fmt.Println(total)
}
