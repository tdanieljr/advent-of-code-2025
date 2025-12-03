package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func day1a() {
	f, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	start := 50
	count := 0
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		l := scanner.Text()
		strInt, err := strconv.Atoi(strings.Replace(strings.Replace(l, "R", "+", 1), "L", "-", 1))
		if err != nil {
			panic(err)
		}

		start = (start + strInt) % 100
		if start == 0 {
			count += 1
		}
	}
	fmt.Printf("Total: %v, Count: %v\n", start, count)

}

func day1b() {
	//var wraps int
	f, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	start := 50
	count := 0
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		l := scanner.Text()
		strInt, err := strconv.Atoi(strings.Replace(strings.Replace(l, "R", "+", 1), "L", "-", 1))
		if err != nil {
			panic(err)
		}
		if strInt > 0 {
			for range strInt {
				start = (start + 1) % 100
				if start == 0 {
					count += 1
				}
			}
		} else {
			for range -strInt {
				start -= 1
				if start == 0 {
					count += 1
				}
				if start == -1 {
					start = 99
				}

			}

		}
	}

	fmt.Printf("Total: %v, Count: %v\n", start, count)

}

func main() {
	fmt.Printf("day1 part 1: \n")
	day1a()
	fmt.Printf("day1 part 2: \n")
	day1b()

}
