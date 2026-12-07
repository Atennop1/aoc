package main

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

type instruction func(int) int

func insert(args ...string) instruction {
	value, _ := strconv.Atoi(args[0])
	return func(input int) int {
		return input*10 + value
	}
}

func multiply(args ...string) instruction {
	value, _ := strconv.Atoi(args[0])
	return func(input int) int {
		return input * value
	}
}

func divide(args ...string) instruction {
	value, _ := strconv.Atoi(args[0])
	return func(input int) int {
		return input / value
	}
}

func replace(args ...string) instruction {
	return func(input int) int {
		result, _ := strconv.Atoi(strings.ReplaceAll(strconv.Itoa(input), args[0], args[1]))
		return result
	}
}

func oct(args ...string) instruction {
	return func(input int) int {
		output := ""
		for input > 0 {
			output = strconv.Itoa(input%8) + output
			input /= 8
		}

		result, _ := strconv.Atoi(output)
		return result
	}
}

func backspace(args ...string) instruction {
	return func(input int) int {
		return input / 10
	}
}

func main() {
	f, err := os.ReadFile("input.txt")
	if err != nil {
		os.Exit(-1)
	}

	rawInstructions := strings.Split(strings.TrimSpace(string(f)), " ")
	registry := map[*regexp.Regexp]func(...string) instruction{
		regexp.MustCompile(`^\[(\d+)\]$`):        insert,
		regexp.MustCompile(`^\[\*(\d+)\]$`):      multiply,
		regexp.MustCompile(`^\[\/(\d+)\]$`):      divide,
		regexp.MustCompile(`^\[(\d+)->(\d+)\]$`): replace,
		regexp.MustCompile(`^\[oct\]$`):          oct,
		regexp.MustCompile(`^\[bksp\]$`):         backspace,
	}

	instructions := make([]instruction, 0, len(rawInstructions))
	for regex, constructor := range registry {
		for _, rawInstruction := range rawInstructions {
			if match := regex.FindStringSubmatch(rawInstruction); match != nil {
				instructions = append(instructions, constructor(match[1:]...))
			}
		}
	}

	set := map[int]struct{}{}
	for _, first := range instructions {
		for _, second := range instructions {
			for _, third := range instructions {
				set[third(second(first(0)))] = struct{}{}
			}
		}
	}

	result := 0
	for number := range set {
		result += number
	}

	fmt.Println(result)
}
