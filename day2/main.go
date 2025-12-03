package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func getInput(p string) []string {
	var input []string
	f, err := os.Open(p)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		s := scanner.Text()
		input = strings.Split(s, ",")
	}
	return input

}

func main() {
	fmt.Printf("Solving day2 part 1:\n")
	day2part1()
	//17077011375
	fmt.Printf("Solving day2 part 2:\n")
	day2part2("input.txt")
	//36037497037

}
