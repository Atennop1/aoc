// failed solution, it uses bruteforce which will obviously hang and fail to find everything
// it works fine for small programs but fails on the actual input

package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type instruction struct {
	execution func(int) int
	condition func(int) bool
}

func dfs(desired int, instructions []instruction) []int {
	if len(instructions) == 0 {
		return []int{desired}
	}

	instr := instructions[0]
	if instr.condition == nil {
		return dfs(instr.execution(desired), instructions[1:])
	}

	var results []int
	if instr.condition(instr.execution(desired)) {
		results = append(results, dfs(instr.execution(desired), instructions[1:])...)
	}

	if !instr.condition(desired) {
		results = append(results, dfs(desired, instructions[1:])...)
	}

	return results
}

func compile(program []string) []instruction {
	instructions := make([]instruction, len(program))
	for i, line := range program {
		command := strings.Split(line, " = ")[1]
		var condition func(int) bool = nil

		if strings.Contains(command, "if") {
			splitted := strings.Split(command, " if ")
			command = splitted[0]
			conditionString := splitted[1]

			if strings.Contains(conditionString, "<") {
				imm, _ := strconv.Atoi(strings.Split(conditionString, " < ")[1])
				condition = func(input int) bool {
					return input < imm
				}
			} else {
				imm, _ := strconv.Atoi(strings.Split(conditionString, " > ")[1])
				condition = func(input int) bool {
					return input > imm
				}
			}
		}

		if strings.Contains(command, "+") {
			imm, _ := strconv.Atoi(strings.Split(command, " + ")[1])
			instructions[len(program)-1-i] = instruction{
				condition: condition,
				execution: func(input int) int {
					return input - imm
				},
			}

			continue
		}

		imm, _ := strconv.Atoi(strings.Split(command, " - ")[0])
		instructions[len(program)-1-i] = instruction{
			condition: condition,
			execution: func(input int) int {
				return imm - input
			},
		}
	}

	return instructions
}

func main() {
	f, err := os.ReadFile("input.txt")
	if err != nil {
		os.Exit(-1)
	}

	fmt.Println(dfs(2026, compile(strings.Split(strings.TrimSpace(string(f)), "\n"))))
}
