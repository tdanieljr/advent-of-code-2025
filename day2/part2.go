package main

import (
	"fmt"
	"slices"
	"strings"
)

func isPatternP2(i int) bool {
	s := fmt.Sprint(i)
	if len(s) == 1 {
		return false
	}
	charSet := make(map[rune]bool)
	for _, a := range s {
		charSet[a] = true
	}
	if len(charSet) == 1 {
		return true
	}
	sArray := strings.Split(s, "")
	for chunksize := 2; chunksize <= len(s)/2; chunksize++ {
		if len(s)%chunksize != 0 {
			continue
		}
		subStrings := make([]string, 0)
		for c := range slices.Chunk(sArray, len(s)/chunksize) {
			subStrings = append(subStrings, strings.Join(c, ""))

		}
		if len(slices.Compact(subStrings)) == 1 {
			return true
		}
	}
	return false
}
func day2part2(p string) {
	fmt.Printf("Getting day2 input:\n")
	input := getInput(p)
	total := 0
	for _, s := range input {
		for i := s[0]; i <= s[1]; i++ {
			if isPatternP2(i) {
				total += i
			}

		}
	}
	fmt.Printf("Part 2 Total: %v\n", total)
}
