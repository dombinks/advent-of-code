package main

import (
	"advent-of-code/utils"
	"fmt"
	"os"
	"strconv"
)

func main() {
	data, err := os.ReadFile("day03.txt")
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
	board := utils.GetBoard(input)
	squares := 0

	for i := range board {
		for j := range board[i] {
			if board[i][j] == '#' {
				for j2 := j + 1; j2 < len(board[i]); j2++ {
					if board[i][j2] == '#' {
						i2 := i + j2 - j
						if utils.OnBoard(board, i2, j) && utils.OnBoard(board, i2, j2) {
							if board[i2][j] == '#' && board[i2][j2] == '#' {
								squares += 1
							}
						}
					}
				}
			}
		}
	}

	return strconv.Itoa(squares)
}

func part2(input string) string {
	board := utils.GetBoard(input)
	squares, _ := strconv.Atoi(part1(input))

	for i := range board {
		for j := range board[i] {
			if board[i][j] == '#' {
				for i2 := i + 1; i2 < len(board); i2++ {
					for j2 := j + 1; j2 < len(board[i2]); j2++ {
						if board[i2][j2] == '#' {
							di := i2 - i
							dj := j2 - j

							i3 := i2 - dj
							j3 := j2 + di

							i4 := i - dj
							j4 := j + di

							if utils.OnBoard(board, i3, j3) && utils.OnBoard(board, i4, j4) {
								if board[i3][j3] == '#' && board[i4][j4] == '#' {
									squares += 1
								}
							}
						}
					}
				}	
			}
		}
	}

	return strconv.Itoa(squares)
}
