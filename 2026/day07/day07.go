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
	data, err := os.ReadFile("day07.txt")
	utils.Check(err)
	input := string(data)
	part := utils.GetPart()

	if part == "1" {
		fmt.Println(part1(input))
	} else if part == "2" {
		fmt.Println(part2(input))
	}
}

func parseBetween(between string) (string, string, string) {
	parts := strings.Split(between, " ")
	return parts[0], parts[3], parts[5]
}

func addBetween(coordinates *map[string][2]int, target string, a string, b string) {

	x1y1 := (*coordinates)[a]
	x1 := x1y1[0]
	y1 := x1y1[1]

	x2y2 := (*coordinates)[b]
	x2 := x2y2[0]
	y2 := x2y2[1]

	dx := max(x1, x2) - min(x1, x2)
	dy := max(y1, y2) - min(y1, y2)
	
	(*coordinates)[target] = [2]int{
		min(x1, x2) + (dx / 2),
		min(y1, y2) + (dy / 2)}
}

func addAlong(coordinates *map[string][2]int, target string, a string, b string) {
	x1y1 := (*coordinates)[a]
	x1 := x1y1[0]
	y1 := x1y1[1]

	x2y2 := (*coordinates)[b]
	x2 := x2y2[0]
	y2 := x2y2[1]

	dx := max(x1, x2) - min(x1, x2)
	dy := max(y1, y2) - min(y1, y2)
	
	(*coordinates)[target] = [2]int{x2 + dx, y2 + dy}
}

func parseFrom(from string) (string, int, int, string) {
	parts := strings.Split(from, " ")
	dxdy := strings.Split(parts[2], ",")
	return parts[0], utils.Extract(strconv.Atoi(dxdy[0])),
		utils.Extract(strconv.Atoi(dxdy[1])), parts[4]
}

func addFrom(coordinates *map[string][2]int, target string, b string,
	dx int, dy int) {

	(*coordinates)[target] = [2]int{
		(*coordinates)[b][0] + dx,
		(*coordinates)[b][1] + dy}
}

func part1(input string) string {
	inputs := strings.Split(strings.TrimSuffix(input, "\n"), "\n")
	
	coordinates := make(map[string][2]int)
	todo := list.New()

	for _, input := range inputs {
		if strings.Contains(input, "is at") {
			parts := strings.Split(input, " ")
			xy := strings.Split(parts[3], ",")
			coordinates[parts[0]] = [2]int{
				utils.Extract(strconv.Atoi(xy[0])),
				utils.Extract(strconv.Atoi(xy[1]))}
		} else {
			todo.PushBack(input)
		}
	}

	e := todo.Front()
	for todo.Len() > 0 {
		part := (e.Value).(string) 

		if strings.Contains(part, "between") {
			middle, a, b := parseBetween(part)
			_, haveMiddle := coordinates[middle]
			_, haveA := coordinates[a]
			_, haveB := coordinates[b]
			if haveA && haveB {
				addBetween(&coordinates, middle, a, b)

				e = e.Next()
				todo.Remove(e.Prev())
			} else if haveA && haveMiddle {
				addAlong(&coordinates, b, a, middle)

				e = e.Next()
				todo.Remove(e.Prev())
			} else if haveB && haveMiddle {
				addAlong(&coordinates, a, b, middle)

				e = e.Next()
				todo.Remove(e.Prev())
			} else {
				e = e.Next()
			}
		} else if strings.Contains(part, "from"){
			a, dx, dy, b := parseFrom(part)

			_, haveA := coordinates[a]
			_, haveB := coordinates[b]

			if haveB {
				addFrom(&coordinates, a, b, dx, dy)

				e = e.Next()
				todo.Remove(e.Prev())
			} else if haveA { 
				addFrom(&coordinates, b, a, -dx, -dy)

				e = e.Next()
				todo.Remove(e.Prev())
			} else {
				e = e.Next()
			}
		} else {
			e = e.Next()
		}

		shovel, a := coordinates["SHOVEL"]
		if a {
			return strconv.Itoa(shovel[0]) +  "," + strconv.Itoa(shovel[1])
		}

		if e == nil {
			e = todo.Front()
		}
	}

	return ""
}

func part2(input string) string {
	return input
}
