// this solution is incorrect, it hangs indefinitely, seems like there is something more complex than bruteforcing shit

package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type point struct {
	// base case
	x int
	y int

	// for the "from" case
	relative string
	offsetX  int
	offsetY  int

	// for the "in-between" case
	start string
	end   string
}

func get(name string, points map[string][]point) point {
	variants := points[name]
	for _, variant := range variants {
		if variant.relative == "" && variant.start == "" {
			return variant
		}
	}

	return point{}
}

func calculate(name string, points map[string][]point) {
	variants := points[name]
	for i, variant := range variants {
		switch {
		case variant.relative != "":
			if get(variant.relative, points) == (point{}) {
				if p := get(name, points); p != (point{}) {
					points[variant.relative] = append(points[variant.relative], point{
						x: p.x - variant.offsetX,
						y: p.y - variant.offsetY,
					})
				}

				continue
			}

			points[name][i] = point{
				x: get(variant.relative, points).x + variant.offsetX,
				y: get(variant.relative, points).y + variant.offsetY,
			}
		case variant.start != "":
			if get(variant.start, points) == (point{}) && get(variant.end, points) == (point{}) {
				continue
			}

			if get(variant.start, points) == (point{}) {
				if p := get(name, points); p != (point{}) {
					points[variant.start] = append(points[variant.start], point{
						x: 2*p.x - get(variant.end, points).x,
						y: 2*p.y - get(variant.end, points).y,
					})
				}

				continue
			}

			if get(variant.end, points) == (point{}) {
				if p := get(name, points); p != (point{}) {
					points[variant.end] = append(points[variant.end], point{
						x: 2*p.x - get(variant.start, points).x,
						y: 2*p.y - get(variant.start, points).y,
					})
				}

				continue
			}

			points[name][i] = point{
				x: (get(variant.start, points).x + get(variant.end, points).x) / 2,
				y: (get(variant.start, points).y + get(variant.end, points).y) / 2,
			}
		default:
		}
	}
}

func main() {
	f, err := os.Open("input.txt")
	if err != nil {
		os.Exit(-1)
	}
	defer f.Close()

	points := make(map[string][]point)
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		if scanner.Err() != err {
			os.Exit(-1)
		}

		if strings.Contains(scanner.Text(), " is at ") {
			splitted := strings.Split(scanner.Text(), " is at ")
			coords := strings.Split(splitted[1], ",")

			x, _ := strconv.Atoi(coords[0])
			y, _ := strconv.Atoi(coords[1])

			points[splitted[0]] = append(points[splitted[0]], point{
				x: x,
				y: y,
			})

			continue
		}

		if strings.Contains(scanner.Text(), " is between ") {
			splitted1 := strings.Split(scanner.Text(), " is between ")
			splitted2 := strings.Split(splitted1[1], " and ")

			points[splitted1[0]] = append(points[splitted1[0]], point{
				start: splitted2[0],
				end:   splitted2[1],
			})

			continue
		}

		splitted1 := strings.Split(scanner.Text(), " is ")
		splitted2 := strings.Split(splitted1[1], " from ")
		coords := strings.Split(splitted2[0], ",")

		offsetX, _ := strconv.Atoi(coords[0])
		offsetY, _ := strconv.Atoi(coords[1])

		points[splitted1[0]] = append(points[splitted1[0]], point{
			relative: splitted2[1],
			offsetX:  offsetX,
			offsetY:  offsetY,
		})
	}

	for get("X", points) == (point{}) {
		for name := range points {
			calculate(name, points)
		}
	}

	target := get("X", points)
	fmt.Printf("%d,%d\n", target.x, target.y)
}
