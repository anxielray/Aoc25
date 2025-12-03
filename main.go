package main

import (
	"os"
	"strconv"
	"strings"
)

// day 1  2025 aoc
func day1(file string) int {
	// open the file passed as argument

	data, _ := os.ReadFile(file)
	lines := string(data)
	dataLines := strings.Split(lines, "\n")

	var (
		counter int
		current int = 50
	)

	for _, line := range dataLines {
		if strings.Contains(line, "R") {
			line = strings.Replace(line, "R", "", 1)
			n, _ := strconv.Atoi(line)
			q := n / 100
			rem := n % 100
			if (rem + current) >= 100 {
				mn := 1
				counter += (q + mn)
				current = (rem + current) % 100
			}else {
				mn := 0
				counter += (q + mn)
				current += rem
			}
		} else if strings.Contains(line, "L") {
			line = strings.Replace(line, "L", "", 1)
			n, _ := strconv.Atoi(line)
			q := n / 100
			rem := n % 100
			if rem >= current && current != 0 {
				mn := 1
				counter += (q + mn)
				current = 100 - (rem - current)
				if current == 100 {
					current = 0
				}
			} else {
				counter += q
				if current == 0 {
					current = 100
				}
				current -= rem
			}
		}
	}
	return counter
}

func main() {
	result := day1("day1/input.txt")
	println(result)
}
