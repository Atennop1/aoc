package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	f, err := os.Open("input.txt")
	if err != nil {
		os.Exit(-1)
	}
	defer f.Close()

	lines := make([]string, 0)
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		if scanner.Err() != nil {
			os.Exit(-1)
		}

		lines = append(lines, scanner.Text())
	}

	result := 0
	for _, line := range lines {
		for period := 1; period <= len(line); period++ {
			valid := true
			for offset := 0; offset < period; offset++ {
				var expected byte
				for i := offset; i < len(line); i += period {
					if line[i] == '?' {
						continue
					}

					if expected == 0 {
						expected = line[i]
						continue
					}

					if line[i] != expected {
						valid = false
						break
					}
				}

				if !valid {
					break
				}
			}

			if valid {
				result += period
				break
			}
		}
	}

	fmt.Println(result)
}
