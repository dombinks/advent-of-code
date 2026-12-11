package main

import (
	"advent-of-code/utils"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	data, err := os.ReadFile("test.txt")
	utils.Check(err)
	input := string(data)
	part := utils.GetPart()

	if part == "1" {
		fmt.Println(part1(input))
	} else if part == "2" {
		fmt.Println(part2(input))
	}
}

func getValue(a string, acc int) int {
	if a == "acc" {
		return acc
	} else {
		return utils.Extract(strconv.Atoi(a))
	}
}

func operation(a string, operator string, b string, acc int) int {
	switch operator {
	case ">":
		if getValue(a, acc) > getValue(b, acc) {
			return 1
		} else {
			return 0
		}
	case "<":
		if getValue(a, acc) < getValue(b, acc) {
			return 1
		} else {
			return 0
		}
	case "+":
		return getValue(a, acc) + getValue(b, acc)
	case "-":
		return getValue(a, acc) - getValue(b, acc)
	default:
		return 0
	}
}

func run(instructions [][]string, start int) string {
	acc := start

	for _, instruction := range instructions {
		if !slices.Contains(instruction, "if") ||
			(operation(instruction[6], instruction[7], instruction[8], acc) == 1) {

			acc = operation(instruction[2], instruction[3], instruction[4], acc)
		}
	}

	return strconv.Itoa(acc)
}

func part1(input string) string {
	instructionStrs := strings.Split(strings.TrimSuffix(input, "\n"), "\n")	
	instructions := make([][]string, len(instructionStrs))

	for i, instructionStr := range instructionStrs {
		instructions[i] = strings.Split(instructionStr, " ")
	}

	return run(instructions, 2026)
}

func operationReverse(a string, operator string, b string) (string, string, string) {

		if operator == "+" {
			if a == "acc" {	
				return "acc", "-", b
			} else {
				return "acc", "-", a
			}
		}
		if operator == "-" {
			if a == "acc" {
				return "acc", "+", b
			} else {
				return a, "-", "acc"
			}
		}

		return a, operator, b
}

func runBranch(instructions [][]string, start int) int {
	if len(instructions) == 0 {
		fmt.Println("Found starting from: ", start)
		return 1
	}
	total := 0

	acc := start

	instruction := instructions[0]
	if !slices.Contains(instruction, "if") {
		acc = operation(instruction[2], instruction[3], instruction[4], acc)
		total += runBranch(instructions[1:], acc)
	} else {
		if operation(instruction[6], instruction[7], instruction[8], acc) == 1 {
			total += runBranch(instructions[1:], acc)
		} else {
			acc = operation(instruction[2], instruction[3], instruction[4], acc)
			total += runBranch(instructions[1:], acc)
		}
	}
		
	return total
}

func part2(input string) string {
	instructionStrs := strings.Split(strings.TrimSuffix(input, "\n"), "\n")	
	instructions := make([][]string, len(instructionStrs))

	for i, instructionStr := range instructionStrs {
		instructions[i] = strings.Split(instructionStr, " ")
		
	}

	rInstructions := make([][]string, len(instructions))

	for i, instruction := range instructions {
		rInstructions[i] = make([]string, len(instruction))
		copy(rInstructions[i], instruction)

		x, y, z := operationReverse(instruction[2], instruction[3], instruction[4])
		
		rInstructions[i][2] = x
		rInstructions[i][3] = y
		rInstructions[i][4] = z
	}

	slices.Reverse(rInstructions)

	/*
	for _, i := range rInstructions {
		fmt.Println(i)
	}
	*/

	/*
	for _, instruction := range rInstructions {
		if !slices.Contains(instruction, "if") {//||
			//(operation(instruction[6], instruction[7], instruction[8], acc) == 1) {

			acc = operation(instruction[2], instruction[3], instruction[4], acc)
		} else {
			fmt.Println(operation(instruction[6], instruction[7], instruction[8], acc) == 1)
		}
	}

	fmt.Println("Found from 2026: ", acc)

	fmt.Println("Check back to 2026:", run(instructions, acc))
	*/

	return strconv.Itoa(runBranch(rInstructions, 2026))
}

// acc = acc + a => acc = acc - a
// acc = a + acc => acc = acc - a
// acc = acc - a => acc = acc + a
// acc = a - acc => acc = a - acc
