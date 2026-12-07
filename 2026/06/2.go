// failed solution which produces 17 possible answers but not a concrete one
// right approach would be to pick some corner as (0, 0) and propagate coords further, but i didn't come up with it and lost
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type node struct {
	id         int
	neighbours []*node
}

type tuple struct {
	node *node
	dist int
}

func d(start, finish *node) int {
	if start == finish {
		return 0
	}

	queue := []tuple{{start, 0}}
	visited := map[*node]bool{start: true}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		for _, neighbour := range current.node.neighbours {
			if neighbour == finish {
				return current.dist + 1
			}

			if !visited[neighbour] {
				visited[neighbour] = true
				queue = append(queue, tuple{neighbour, current.dist + 1})
			}
		}
	}

	return -1
}

func main() {
	f, err := os.Open("input.txt")
	if err != nil {
		os.Exit(-1)
	}
	defer f.Close()

	nodes := make(map[int]*node)
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		if scanner.Err() != nil {
			os.Exit(-1)
		}

		add := func(input string) *node {
			id, _ := strconv.Atoi(input)
			if n := nodes[id]; n != nil {
				return n
			}

			n := &node{
				id:         id,
				neighbours: make([]*node, 0),
			}

			nodes[id] = n
			return n
		}

		splitted := strings.Split(scanner.Text(), "-")
		left := add(splitted[0])

		for neighbour := range strings.SplitSeq(splitted[1], ",") {
			right := add(neighbour)
			left.neighbours = append(left.neighbours, right)
			right.neighbours = append(right.neighbours, left)
		}
	}

	anchors := map[*node][2]int{
		nodes[1]: {47, 30},
		nodes[2]: {29, 59},
		nodes[3]: {56, 35},
	}

	freq := make(map[string]int)
	for anchor, coord := range anchors {
		dist := d(anchor, nodes[2026])
		for i := range dist {
			add := func(newCoord string) {
				freq[newCoord]++
				if freq[newCoord] == 3 {
					fmt.Println(newCoord)
				}
			}

			coords := map[string]struct{}{
				fmt.Sprintf("%d,%d", coord[0]+dist-i, coord[1]+i): struct{}{},
				fmt.Sprintf("%d,%d", coord[0]+dist-i, coord[1]-i): struct{}{},
				fmt.Sprintf("%d,%d", coord[0]-dist+i, coord[1]+i): struct{}{},
				fmt.Sprintf("%d,%d", coord[0]-dist+i, coord[1]-i): struct{}{},
			}

			for newCoord := range coords {
				add(newCoord)
			}
		}
	}
}
