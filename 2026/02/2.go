package main

import (
	"fmt"
	"maps"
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

func d(first, second rune) int {
	if positions[second] >= positions[first] {
		return positions[first] + (6 - positions[second])
	}

	return positions[first] - positions[second]
}

func main() {
	f, err := os.ReadFile("input.txt")
	if err != nil {
		os.Exit(-1)
	}

	program := strings.TrimSpace(string(f))
	frequencies := make(map[rune]int)
	for _, waypoint := range program {
		frequencies[waypoint]++
	}

	total := 0
	current := 'r'
	for range len(program) {
		if frequencies[current] > 0 {
			total += 6
			frequencies[current]--
			continue
		}

		next := current
		for waypoint := range maps.Keys(positions) {
			if frequencies[waypoint] > 0 && (next == current || d(waypoint, current) > d(next, current)) {
				next = waypoint
			}
		}

		total += d(next, current)
		frequencies[next]--
		current = next
	}

	fmt.Println(total)
}
