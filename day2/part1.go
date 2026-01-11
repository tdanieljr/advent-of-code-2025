package main

import (
	"fmt"
)

func isPatternP1(i int) bool {
	s := fmt.Sprint(i)
	return s[:len(s)/2] == s[len(s)/2:]
}
func day2part1() {
	fmt.Printf("Getting day2 input:\n")
	input := getInput("input.txt")
	total := 0
	for _, s := range input {

		for i := s[0]; i <= s[1]; i++ {
			if isPatternP1(i) {
				total += i
			}

		}
	}
	fmt.Printf("Part 1 Total: %v\n", total)
}
