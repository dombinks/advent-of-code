package main

import (
	"advent-of-code/utils"
	"fmt"
	"os"
)

func main() {
	data, err := os.ReadFile("day00.txt")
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
	return input
}

func part2(input string) string {
	return input
}
