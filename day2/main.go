package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func getInput(p string) [][]int {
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
	out := make([][]int, 0)
	for _, v := range input {
		start, err := strconv.Atoi(strings.Split(v, "-")[0])
		if err != nil {
			panic(err)
		}
		end, err := strconv.Atoi(strings.Split(v, "-")[1])
		if err != nil {
			panic(err)
		}
		out = append(out, []int{start, end})

	}
	return out

}

func main() {
	fmt.Printf("Solving day2 part 1:\n")
	day2part1()
	//17077011375
	fmt.Printf("Solving day2 part 2:\n")
	day2part2("input.txt")
	//36037497037

}
