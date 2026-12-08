package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	f, err := os.Open("input.txt")
	if err != nil {
		os.Exit(-1)
	}
	defer f.Close()

	parameters := make(map[string]string)
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		splitted := strings.Split(scanner.Text(), ": ")
		parameters[splitted[0]] = splitted[1]
	}

	if scanner.Err() != nil {
		os.Exit(-1)
	}

	seed := parameters["Seed"]
	start, _ := strconv.Atoi(parameters["Password start"])
	length, _ := strconv.Atoi(parameters["Password length"])
	raw := seed

	counter := 0
	for len(raw) < start+length-1 {
		runes := []rune(raw[counter : 2*counter+1])
		slices.Reverse(runes)
		raw += string(runes)
		counter++
	}

	fmt.Println(raw[start-1 : start-1+length])
}
