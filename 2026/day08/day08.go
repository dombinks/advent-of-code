package main

import (
	"advent-of-code/utils"
	"fmt"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	data, err := os.ReadFile("day08.txt")
	//data, err := os.ReadFile("test.txt")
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
	lines := strings.Split(strings.TrimSuffix(input, "\n"), "\n")
	
	seed := strings.Split(lines[0], " ")[1]
	start := utils.Extract(strconv.Atoi(strings.Split(lines[1], " ")[2]))
	length := utils.Extract(strconv.Atoi(strings.Split(lines[2], " ")[2]))

	password := []byte(seed)
	for i := 1; len(password) < start + length; i++ {
		fmt.Println(string(password))
		
		substr := slices.Clone(password[i-1:i+i-1])
		slices.Reverse(substr)

		password = append(password, substr...)
	}

	return string(password[start-1:start-1+length])
}

func getN(l int, i int) int {
	return int(math.Ceil((-1 + math.Sqrt(float64(1 + (8 * (i - l))))) / 2))
}

func part2(input string) string {
	lines := strings.Split(strings.TrimSuffix(input, "\n"), "\n")
	
	seed := strings.Split(lines[0], " ")[1]
	l := len(seed)
	start := utils.Extract(strconv.Atoi(strings.Split(lines[1], " ")[2]))
	//start = start + 100000000000000
	length := utils.Extract(strconv.Atoi(strings.Split(lines[2], " ")[2]))


	positions := make([]int, length)
	for i := 0; i < length; i++ {
		positions[i] = start + i
	}

	//for slices.Max(positions) > length {
	for e := 0; e < 2; e++ {
		fmt.Println("Positions: ", positions)

		n := getN(l, slices.Max(positions))
		end := ((n * (n + 1)) / 2) + l
		fmt.Println("n: ", n, "end: ", end)

		for i := 0; i < length; i++ {
			positions[i] = n + (end - positions[i])
		}
	}

	fmt.Println(positions)
	return strconv.Itoa(start)
}
