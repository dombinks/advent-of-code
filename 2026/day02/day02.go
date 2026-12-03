package main

import (
	"advent-of-code/utils"
	"fmt"
	"os"
	"sort"
	"strings"
	"strconv"
)

func main() {
	data, err := os.ReadFile("day02.txt")
	utils.Check(err)
	input := string(data)
	part := utils.GetPart()

	if part == "1" {
		fmt.Println(part1(input))
	} else if part == "2" {
		fmt.Println(part2(input))
	}
}

func part1(input string) string {
	colors := map[rune]int{
		'r': 1,
		'o': 2,
		'y': 3,
		'g': 4,
		'b': 5,
		'v': 6,
	}

	dist := 0
	last := 'r'

	for _, c := range input {
		step := colors[c] - colors[last]
		if step <= 0 {
			step += 6
		}

		dist += step
		last = c
	}

	return strconv.Itoa(dist)
}

func part2(input string) string {
	colors := [6]rune{'r', 'v', 'b', 'g', 'y', 'o'}

	counts := make(map[rune]int)
	for _, c := range input {
		counts[c] += 1
	}

	input = ""
	for _, c := range colors {
		for _ = range counts[c] {
			input = input + string(c)
		}
	}

	return part1(input)
}
