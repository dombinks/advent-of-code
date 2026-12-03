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
	data, err := os.ReadFile("day01.txt")
	utils.Check(err)
	input := string(data)
	part := utils.GetPart()

	if part == "1" {
		fmt.Println(run(input, 1))
	} else if part == "2" {
		fmt.Println(run(input, 2))
	}
}

func run(input string, part int) string {
	input = strings.TrimSuffix(input, "\n")
	inventory := strings.Split(input, "\n")
	counts := make(map[int]int)
	for _, idStr := range inventory {
		id, _ := strconv.Atoi(idStr)
		counts[id] += 1
	}

	ids := make([]int, 0)
	for id := range counts {
		ids = append(ids, id)
	}

	sort.SliceStable(ids, func(i, j int) bool {
		if part == 1 {
			return counts[ids[i]] > counts[ids[j]]
		} else {
			return counts[ids[i]] < counts[ids[j]]
		}
	})

	product := ids[0] * ids[1] * ids[2]

	return strconv.Itoa(product)
}
