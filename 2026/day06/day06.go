package main

import (
	"advent-of-code/utils"
	"fmt"
	"os"
	"slices"
	"strings"
)

func main() {
	data, err := os.ReadFile("day06.txt")
	utils.Check(err)
	input := string(data)
	part := utils.GetPart()

	if part == "1" {
		fmt.Println(part1(input))
	} else if part == "2" {
		fmt.Println(part2(input))
	}
}

func getConnections(input string) map[string][]string {
	input = strings.TrimSuffix(input, "\n")
	inputs := strings.Split(input, "\n")
	connections := make(map[string][]string, 0)

	for _, input := range inputs {
		lights := strings.Split(input, "-")
		source := lights[0]
		destinations := strings.Split(lights[1], ",")

		for _, destination := range destinations {
			if !slices.Contains(connections[source], destination) {
				connections[source] = append(connections[source], destination)
			}

			if !slices.Contains(connections[destination], source) {
				connections[destination] = append(connections[destination], source)
			}
		}
	}

	return connections
}

func bfs(connections *map[string][]string, edges []string) string {
	innerEdges := make([]string, 0)

	for _, source := range edges {
		for _, destination := range (*connections)[source] {
			if !slices.Contains(edges, destination) {
				if !slices.Contains(innerEdges, destination) {
					innerEdges = append(innerEdges, destination)
				}

				i := slices.Index((*connections)[destination], source)
				(*connections)[destination] = append(
					(*connections)[destination][:i],
					(*connections)[destination][i+1:]...)
			}
		}
	}

	if len(edges) == 1 {
		return edges[0]
	}

	return bfs(connections, innerEdges)
}


func part1(input string) string {
	connections := getConnections(input)
	edges := make([]string, 0)
	
	for light, adjacent := range connections {
		if len(adjacent) < 4 {
			edges = append(edges, light)
		}
	}

	return bfs(&connections, edges)
}

func part2(input string) string {
	connections := getConnections(input)
	edges := make([]string, 0)
	corners := make([]string, 0)
	
	for light, adjacent := range connections {
		if len(adjacent) == 3 {
			edges = append(edges, light)
		} else if len(adjacent) == 2 {
			corners = append(corners, light)
		} else {
			return light
		}
	}

	return bfsP(&connections, edges, corners, )
}

// Get all edges and corners
// Assign first corner
// Assign edges from corners to next corner, and repeat for full perimeter
// 1. Get inner edges and corners
// 2. Assign corners based upon 2 outers connecting to that corner
// 3. Assign edge of sides based upon going from that corner
// 4. GOTO 1 until reach a light with no adjacent i.e. centre
// 5. Rotate grid to match coordinates of 1, 2,3 
// 6. Get coordinates of 2026
