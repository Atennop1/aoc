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

func dfs(input int, instructions []instruction, seen map[int]bool) {
	seen[input] = true
	for _, instruction := range instructions {
		output := instruction(input)
		if output <= 9999 && !seen[output] {
			dfs(output, instructions, seen)
		}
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

	result := 0
	numbers := map[int]bool{}
	dfs(0, instructions, numbers)
	for number := range numbers {
		result += number
	}

	fmt.Println(result)
}
