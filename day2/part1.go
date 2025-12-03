package main

import (
	"fmt"
	"strconv"
	"strings"
)

func isPattern(i int) bool {
	s := fmt.Sprint(i)
	if len(s)%2 != 0 {
		return false
	}
	charSet := make(map[rune]bool)
	for _, a := range s {
		charSet[a] = true
	}
	if len(charSet) == 1 {
		return true
	}
	fh := s[:len(s)/2]
	lh := s[len(s)/2:]
	return fh == lh
}
func day2part1() {
	fmt.Printf("Getting day2 input:\n")
	input := getInput("input.txt")
	total := 0
	for _, s := range input {
		start, err := strconv.Atoi(strings.Split(s, "-")[0])
		if err != nil {
			panic(err)
		}
		end, err := strconv.Atoi(strings.Split(s, "-")[1])
		if err != nil {
			panic(err)
		}

		for i := start; i <= end; i++ {
			if isPattern(i) {
				total += i
			}

		}
	}
	fmt.Printf("Part 1 Total: %v\n", total)
}
