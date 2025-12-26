package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed inputs/07.txt
var inputs string

func main() {
	part1(inputs)
	part2(inputs)
}

func part1(input string) {
	res := 0
	lines := strings.Split(input, "\n")
	diagram := make([][]string, 0)
	for _, line := range lines {
		diagram = append(diagram, strings.Split(line, ""))
	}

	// Find Start position
	var indX, indY int
	for y, row := range diagram {
		for x, val := range row {
			if val == "S" {
				indX = x
				indY = y
			}
		}
	}

	// Let's place the first beam
	diagram[indY+1][indX] = "|"

	// Complete the diagram
	for y := indY + 1; y < len(diagram)-1; y++ {
		for x := 0; x < len(diagram[y])-1; x++ {
			if diagram[y][x] == "|" {
				if diagram[y+1][x] == "^" {
					diagram[y+1][x+1] = "|"
					diagram[y+1][x-1] = "|"
					res++
				} else {
					diagram[y+1][x] = "|"
				}
			}
		}
	}

	// for _, d := range diagram {
	// 	fmt.Println(d)
	// }

	fmt.Printf("Part1: %d\n", res)
}

func part2(input string) {
	res := 0

	fmt.Printf("Part2: %d\n", res)
}
