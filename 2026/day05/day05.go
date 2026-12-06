package main

import (
	"advent-of-code/utils"
	"fmt"
	"os"
	"strings"
	"strconv"
)

func main() {
	data, err := os.ReadFile("day05.txt")
	utils.Check(err)
	input := string(data)
	part := utils.GetPart()

	if part == "1" {
		fmt.Println(part1(input))
	} else if part == "2" {
		fmt.Println(part2(input))
	}
}

func executeInstruction(instruction *string, time int) int {
	if (*instruction)[0] == '*' {
		return time * utils.Extract(strconv.Atoi((*instruction)[1:]))
	} else if (*instruction)[0] == '/' {
		return time / utils.Extract(strconv.Atoi((*instruction)[1:]))
	} else if strings.Contains(*instruction, "->") {
		ab := strings.Split(*instruction, "->")
		timeStr := strings.ReplaceAll(strconv.Itoa(time), ab[0], ab[1])
		return utils.Extract(strconv.Atoi(timeStr))
	} else if *instruction == "oct" {
		return utils.Extract(strconv.Atoi(strconv.FormatInt(int64(time), 8)))
	} else if *instruction == "bksp" {
		return time / 10
	} else {
		return (time * 10) + utils.Extract(strconv.Atoi(*instruction))
	}
}

func part1(input string) string {
	input = strings.TrimSuffix(input, "\n")
	input = strings.ReplaceAll(input, "[", "")
	input = strings.ReplaceAll(input, "]", "")
	instructions := strings.Split(input, " ")
	sum := 0
	seen := make(map[int]bool, 0)
	
	for i := 0; i < len(instructions); i++ {
		timeI := executeInstruction(&instructions[i], 0)

		if !seen[timeI] {
			sum += timeI
			seen[timeI] = true
		}

		for j := 0; j < len(instructions); j++ {
			timeJ := executeInstruction(&instructions[j], timeI)

			if !seen[timeJ] {
				sum += timeJ
				seen[timeJ] = true
			}

			for k := 0; k < len(instructions); k++ {
				timeK := executeInstruction(&instructions[k], timeJ)

				if !seen[timeK] {
					sum += timeK
					seen[timeK] = true
				}
			}
		}
	}

	return strconv.Itoa(sum)
}

func dfs(time int, instructions *[]string, seen *map[int]bool) int {
	sum := 0

	for _, instruction := range *instructions {
		timeI := executeInstruction(&instruction, time)

		if !(*seen)[timeI] && timeI <= 9999 {
			sum += timeI
			(*seen)[timeI] = true
			sum += dfs(timeI, instructions, seen)
		}
	}

	return sum
}

func part2(input string) string {
	input = strings.TrimSuffix(input, "\n")
	input = strings.ReplaceAll(input, "[", "")
	input = strings.ReplaceAll(input, "]", "")
	instructions := strings.Split(input, " ")
	seen := make(map[int]bool, 0)

	return strconv.Itoa(dfs(0, &instructions, &seen))
}
