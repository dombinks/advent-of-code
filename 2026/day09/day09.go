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

func processHash(board *[][]byte, y int, x int) {
	b := *board

	if utils.OnBoard(b, y-1, x) && b[y-1][x] == '.' {
	// if up is broken
		if utils.OnBoard(b, y-1, x-1) && utils.OnBoard(b, y-1, x+1) {
		// if middle
			if connectsRight(b[y-1][x-1]) && connectsLeft(b[y-1][x+1]) {
			// if connects across
				b[y-1][x] = '-'
			} else if connectsRight(b[y-1][x-1]) && !connectsLeft(b[y-1][x+1]){
			// if blocked right
				b[y-1][x] = 'J'
			} else if !connectsRight(b[y-1][x-1]) && connectsLeft(b[y-1][x+1]){
			// if blocked left
				b[y-1][x] = 'L'
			}
		} else if utils.OnBoard(b, y-1, x-1) && connectsRight(b[y-1][x-1]){
		// if right border and connects from left 
			b[y-1][x] = 'J'	
		} else if utils.OnBoard(b, y-1, x+1) && connectsLeft(b[y-1][x+1]){
		// if left border and connects from right
			b[y-1][x] = 'L'	
		}
	} else if utils.OnBoard(b, y+1, x) && b[y+1][x] == '.' {
	// if down is broken
		if utils.OnBoard(b, y+1, x-1) && utils.OnBoard(b, y+1, x+1) {
		// if middle
			if connectsRight(b[y+1][x-1]) && connectsLeft(b[y+1][x+1]) {
			// if connects across
				b[y+1][x] = '-'
			} else if connectsRight(b[y+1][x-1]) && !connectsLeft(b[y+1][x+1]){
			// if blocked right
				b[y+1][x] = '7'
			} else if !connectsRight(b[y+1][x-1]) && connectsLeft(b[y+1][x+1]){
			// if blocked left
				b[y+1][x] = 'F'
			}
		} else if utils.OnBoard(b, y+1, x-1) && connectsRight(b[y+1][x-1]){
		// if right border and connects from left 
			b[y+1][x] = '7'	
		} else if utils.OnBoard(b, y+1, x+1) && connectsLeft(b[y+1][x+1]){
		// if left border and connects from right
			b[y+1][x] = 'F'	
		}
	} else if utils.OnBoard(b, y, x-1) && b[y][x-1] == '.' {
	// if left is broken
		if utils.OnBoard(b, y+1, x-1) && utils.OnBoard(b, y-1, x-1) {
		// if middle
			if connectsDown(b[y+1][x-1]) && connectsUp(b[y-1][x-1]) {
			// if connects across
				b[y][x-1] = '|'
			} else if !connectsDown(b[y-1][x-1]) && connectsUp(b[y+1][x-1]){
			// if blocked up
				b[y][x-1] = '7'
			} else if connectsDown(b[y-1][x-1]) && !connectsUp(b[y+1][x-1]){
			// if blocked down
				b[y][x-1] = 'J'
			}
		} else if utils.OnBoard(b, y+1, x-1) && connectsUp(b[y+1][x-1]){
		// if top border and connects from bottom
			b[y][x-1] = '7'	
		} else if utils.OnBoard(b, y-1, x-1) && connectsDown(b[y-1][x-1]){
		// if bottom border and connects from top
			b[y][x-1] = 'J'	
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

	for i := 0; i < len(board); i++ {
		for j := 0; j < len(board[i]); j++ {
			if board[i][j] == '#' {
				processHash(&board, i, j)
			}
		}
	}


	fmt.Println("")
	utils.PrintBoard(board)
	return ""
}

func part2(input string) string {
	return input
}
