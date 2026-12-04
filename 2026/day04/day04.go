package main

import (
	"advent-of-code/utils"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	data, err := os.ReadFile("day04.txt")
	utils.Check(err)
	input := string(data)
	part := utils.GetPart()

	if part == "1" {
		fmt.Println(part1(input))
	} else if part == "2" {
		fmt.Println(part2(input))
	}
}

func cmpParts(parts []string) bool {
	for i := 0; i < len(parts[0]); i++ {
		c := parts[0][i]

		for j := 1; j < len(parts) - 1; j++ {
			if c == '?' {
				c = parts[j][i]
			} else if parts[j][i] != c && parts[j][i] != '?' {
				return false
			}	
		}


		last := parts[len(parts)-1]
		if i < len(last) && last[i] != c && last[i] != '?' && c != '?' {
			return false
		}
	}

	return true
}

func findInstructions(barcode string) int {
	for i := 1; i <= len(barcode); i++ {
		parts := utils.SplitN(barcode, i)

		if cmpParts(parts) {
			return i
		}
	}

	return 0
}


func part1(input string) string {
	barcodes := strings.Split(strings.TrimSuffix(input, "\n"), "\n")
	instructions := 0

	for _, barcode := range barcodes {
		instructions += findInstructions(barcode)	
	}

	return strconv.Itoa(instructions)
}

func part2(input string) string {
	barcode := strings.ReplaceAll(input, "\n", "")
	return strconv.Itoa(findInstructions(barcode))
}
