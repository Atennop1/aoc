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

func calculate(name string, points map[string]point) {
	switch {
	case points[name].relative != "":
		calculate(points[name].relative, points)
		points[name] = point{
			x: points[points[name].relative].x + points[name].offsetX,
			y: points[points[name].relative].y + points[name].offsetY,
		}
	case points[name].start != "":
		calculate(points[name].start, points)
		calculate(points[name].end, points)

		points[name] = point{
			x: (points[points[name].start].x + points[points[name].end].x) / 2,
			y: (points[points[name].start].y + points[points[name].end].y) / 2,
		}
	default:
	}
}

func main() {
	f, err := os.Open("input.txt")
	if err != nil {
		os.Exit(-1)
	}
	defer f.Close()

	points := make(map[string]point)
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

			points[splitted[0]] = point{
				x: x,
				y: y,
			}

			continue
		}

		if strings.Contains(scanner.Text(), " is between ") {
			splitted1 := strings.Split(scanner.Text(), " is between ")
			splitted2 := strings.Split(splitted1[1], " and ")

			points[splitted1[0]] = point{
				start: splitted2[0],
				end:   splitted2[1],
			}

			continue
		}

		splitted1 := strings.Split(scanner.Text(), " is ")
		splitted2 := strings.Split(splitted1[1], " from ")
		coords := strings.Split(splitted2[0], ",")

		offsetX, _ := strconv.Atoi(coords[0])
		offsetY, _ := strconv.Atoi(coords[1])

		points[splitted1[0]] = point{
			relative: splitted2[1],
			offsetX:  offsetX,
			offsetY:  offsetY,
		}
	}

	calculate("SHOVEL", points)
	target := points["SHOVEL"]
	fmt.Printf("%d,%d\n", target.x, target.y)
}
