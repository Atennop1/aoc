package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	f, err := os.Open("input.txt")
	if err != nil {
		os.Exit(-1)
	}
	defer f.Close()

	acc := 2026
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		command := strings.Split(scanner.Text(), " = ")[1]
		condition := true

		if strings.Contains(command, "if") {
			splitted := strings.Split(command, " if ")
			command = splitted[0]
			conditionString := splitted[1]

			if strings.Contains(conditionString, "<") {
				imm, _ := strconv.Atoi(strings.Split(conditionString, " < ")[1])
				condition = acc < imm
			} else {
				imm, _ := strconv.Atoi(strings.Split(conditionString, " > ")[1])
				condition = acc > imm
			}
		}

		if !condition {
			continue
		}

		if strings.Contains(command, "+") {
			imm, _ := strconv.Atoi(strings.Split(command, " + ")[1])
			acc += imm
			continue
		}

		imm, _ := strconv.Atoi(strings.Split(command, " - ")[0])
		acc = imm - acc
	}

	if scanner.Err() != nil {
		os.Exit(-1)
	}

	fmt.Println(acc)
}
