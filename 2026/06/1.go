package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

type node struct {
	id         int
	neighbours []*node
}

func dfs(start *node, steps int, seen map[*node]int, reachable map[*node]bool) {
	reachable[start] = true
	if steps == 0 || seen[start] >= steps {
		return
	}

	seen[start] = steps
	for _, neighbour := range start.neighbours {
		dfs(neighbour, steps-1, seen, reachable)
	}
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

	corners := make([]*node, 0)
	for _, node := range nodes {
		if len(node.neighbours) == 2 {
			corners = append(corners, node)
		}
	}

	freq := make(map[*node]int)
	steps := int(math.Sqrt(float64(len(nodes)))) - 1
	for _, corner := range corners {
		reachable := make(map[*node]bool)
		dfs(corner, steps, make(map[*node]int), reachable)

		for n := range reachable {
			freq[n]++
			if freq[n] == 4 {
				fmt.Println(n.id)
				return
			}
		}
	}
}
