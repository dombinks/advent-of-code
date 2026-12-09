package main

import (
	"advent-of-code/utils"
	"fmt"
	"os"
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

func connectsUp(t byte) bool {
	return t == 'L' || t == 'J' || t == '|'
}

func connectsDown(t byte) bool {
	return t == 'F' || t == '7' || t == '|'
}

func connectsLeft(t byte) bool {
	return t == 'J' || t == '7' || t == '-'
}

func connectsRight(t byte) bool {
	return t == 'L' || t == 'F' || t == '-'
}


func checkBlocks(b *[][]byte, y int, x int) (bool, bool, bool, bool){
	up, down, left, right := true, true, true, true
	board := *b

	if utils.OnBoard(board, y-1, x) && (connectsDown(board[y-1][x]) ||
		board[y-1][x] == '.') {

		up = false
	}
	if utils.OnBoard(board, y+1, x) && (connectsUp(board[y+1][x]) ||
		board[y+1][x] == '.') {

		down = false
	}
	if utils.OnBoard(board, y, x-1) && (connectsRight(board[y][x-1]) ||
		board[y][x-1] == '.') {

		left = false
	}
	if utils.OnBoard(board, y, x+1) && (connectsLeft(board[y][x+1]) ||
		board[y][x+1] == '.') {

		right = false
	}

	return up, down, left, right
}

func checkBlocksStrict(b *[][]byte, y int, x int) (bool, bool, bool, bool){
	up, down, left, right := true, true, true, true
	board := *b

	if utils.OnBoard(board, y-1, x) && connectsDown(board[y-1][x]) {
		up = false
	}
	if utils.OnBoard(board, y+1, x) && connectsUp(board[y+1][x]) {
		down = false
	}
	if utils.OnBoard(board, y, x-1) && connectsRight(board[y][x-1]) {
		left = false
	}
	if utils.OnBoard(board, y, x+1) && connectsLeft(board[y][x+1]) {
		right = false
	}

	return up, down, left, right
}

func damaged(b *[][]byte, y int, x int) {
	sUp, sDown, sLeft, sRight := checkBlocksStrict(b, y, x)

	if sUp && sDown && !sLeft && !sRight {
		(*b)[y][x] = '-'
	} else if sUp && sLeft && !sDown && !sRight {
		(*b)[y][x] = 'F'
	} else if sUp && sRight && !sDown && !sLeft {
		(*b)[y][x] = '7'
	} else if sDown && sLeft && !sUp && !sRight {
		(*b)[y][x] = 'L'
	} else if sDown && sRight && !sUp && !sLeft {
		(*b)[y][x] = 'J'
	} else if sLeft && sRight && !sUp && !sDown {
		(*b)[y][x] = '|'
	}
}

func trace(b *[][]byte, y int, x int,
	up bool, down bool, left bool, right bool) {

	board := *b

	if up {
		bUp, _, bLeft, bRight := checkBlocks(b, y-1, x)

		if bUp && bLeft && !bRight {
				board[y-1][x] = 'F'
		} else if bUp && bRight && !bLeft {
				board[y-1][x] = '7'
		} else if bLeft && bRight && !bUp {
				board[y-1][x] = '|'
		}

	}
	if down {
		_, bDown, bLeft, bRight := checkBlocks(b, y+1, x)

		if bDown && bLeft && !bRight {
				board[y+1][x] = 'L'
		} else if bDown && bRight && !bLeft {
				board[y+1][x] = 'J'
		} else if bLeft && bRight && !bDown {
				board[y+1][x] = '|'
		}

	}
	if left {
		bUp, bDown, bLeft, _ := checkBlocks(b, y, x-1)

		if bLeft && bUp && !bDown {
				board[y][x-1] = 'F'
		} else if bLeft && bDown && !bUp {
				board[y][x-1] = 'L'
		} else if bUp && bDown && !bLeft {
				board[y][x-1] = '-'
		}

	}
	if right {
		bUp, bDown, _, bRight := checkBlocks(b, y, x+1)

		if bRight && bUp && !bDown {
				board[y][x+1] = '7'
		} else if bRight && bDown && !bUp {
				board[y][x+1] = 'J'
		} else if bUp && bDown && !bRight {
				board[y][x+1] = '-'
		}
	}
}

func part1(input string) string {
	board := utils.GetBoard(input)
	board[0][0] = 'F'
	board[0][len(board[0])-1] = '7'
	board[len(board)-1][0] = 'L'
	board[len(board)-1][len(board[0])-1] = 'J'

	utils.PrintBoard(board)

	for k := 0; k < 100; k++ {

		for i := 0; i < len(board); i++ {
			for j := 0; j < len(board[i]); j++ {

				if board[i][j] == '.' {
					damaged(&board, i, j)
				} else if board[i][j] == 'F' {
					trace(&board, i, j, false, true, false, true)
				} else if board[i][j] == 'L' {
					trace(&board, i, j, true, false, false, true)
				} else if board[i][j] == '7' {
					trace(&board, i, j, false, true, true, false)
				} else if board[i][j] == 'J' {
					trace(&board, i, j, true, false, true, false)
				} else if board[i][j] == '|' {
					trace(&board, i, j, true, true, false, false)
				} else if board[i][j] == '-' {
					trace(&board, i, j, false, false, true, true)
				}
			}
		}

		fmt.Println("")
		utils.PrintBoard(board)
	}

	return ""
}

func part2(input string) string {
	return input
}
