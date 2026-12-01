package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

type pair struct {
	id     int
	amount int
}

func main() {
	f, err := os.ReadFile("input.txt")
	if err != nil {
		os.Exit(-1)
	}

	frequencies := map[int]int{}
	for line := range strings.SplitSeq(string(f[:len(f)-1]), "\n") {
		id, _ := strconv.Atoi(line)
		frequencies[id]++
	}

	pairs := make([]pair, 0, len(frequencies))
	for id, amount := range frequencies {
		pairs = append(pairs, pair{id, amount})
	}

	// literally one line change bro
	slices.SortFunc(pairs, func(first, second pair) int {
		return cmp.Compare(first.amount, second.amount)
	})

	fmt.Println(pairs[0].id * pairs[1].id * pairs[2].id)
}
