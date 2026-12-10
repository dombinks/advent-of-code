package main

import (
	"advent-of-code/utils"
	"container/list"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	data, err := os.ReadFile("day10.txt")
	utils.Check(err)
	input := string(data)
	part := utils.GetPart()

	if part == "1" {
		fmt.Println(part1(input))
	} else if part == "2" {
		fmt.Println(part2(input))
	}
}

func findRobots(b *[][]byte) [][2]int {
	robots := make([][2]int, 0)
	board := *b

	for i := 0; i < len(board); i++ {
		for j := 0; j < len(board[i]); j++ {
			if board[i][j] == '@' {
				robots = append(robots, [2]int{i, j})
			}
		}
	}

	return robots
}

func bfs(b *[][]byte, yx [2]int) int {
	board := *b
	steps := 0
	current := list.New()
	current.PushBack(yx)

	for current.Len() > 0{
		next := list.New()		

		curr := current.Front()
		for curr != nil {
			cyx := (curr.Value).([2]int)
			cy := cyx[0]
			cx := cyx[1]
			
			if board[cy][cx] == 'S' {
				return steps
			} else {
				board[cy][cx] = '#'
			}

			if utils.OnBoard(board, cy-1, cx) && board[cy-1][cx] != '#' {
				next.PushBack([2]int{cy-1, cx})
			}
			if utils.OnBoard(board, cy+1, cx) && board[cy+1][cx] != '#' {
				next.PushBack([2]int{cy+1, cx})
			}
			if utils.OnBoard(board, cy, cx-1) && board[cy][cx-1] != '#' {
				next.PushBack([2]int{cy, cx-1})
			}
			if utils.OnBoard(board, cy, cx+1) && board[cy][cx+1] != '#' {
				next.PushBack([2]int{cy, cx+1})
			}

			curr = curr.Next()
		}

		steps += 1
		current = next
	}

	return steps
}

func part1(input string) string {
	boardsStr := strings.Split(strings.TrimSuffix(input, "\n"), "\n\n")

	boards := make([][][]byte, 0)
	for _, boardStr := range boardsStr {
		boards = append(boards, utils.GetBoard(boardStr))
	}

	total := 1

	for _, board := range boards {
		robots := findRobots(&board)
		section := 0

		for _, robot := range robots {
			section += bfs(&board, robot)
		}

		total *= section
	}

	return strconv.Itoa(total)
}

func part2(input string) string {
	return input
}
