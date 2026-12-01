package main

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"
)

//go:embed inputs/01.txt
var inputs string

func main() {
	part1(inputs)
	part2(inputs)
}

func part1(input string) {
	lines := strings.Split(input, "\n")
	idCountMap := make(map[string]int)
	for _, line := range lines {
		idCountMap[line]++
	}

	resEntry := Top3(idCountMap)

	res := 1
	for _, e := range resEntry {
		res *= e.key
	}

	fmt.Printf("Part1: %d\n", res)
}

func part2(input string) {
	lines := strings.Split(input, "\n")
	idCountMap := make(map[string]int)
	for _, line := range lines {
		idCountMap[line]++
	}

	resEntry := Bottom3(idCountMap)

	res := 1
	for _, e := range resEntry {
		res *= e.key
	}

	fmt.Printf("Part2: %d\n", res)
}

type entry struct {
	key   int
	value int
}

func Top3(m map[string]int) []entry {
	top := make([]entry, 0, 3)

	for k, v := range m {
		kInt, _ := strconv.Atoi(k)
		e := entry{key: kInt, value: v}

		i := 0
		for i < len(top) && top[i].value >= v {
			i++
		}

		if i >= 3 {
			continue
		}

		top = append(top, entry{})
		copy(top[i+1:], top[i:])
		top[i] = e

		if len(top) > 3 {
			top = top[:3]
		}
	}

	return top
}

func Bottom3(m map[string]int) []entry {
	bottom := make([]entry, 0, 3)

	for k, v := range m {
		kInt, _ := strconv.Atoi(k)
		e := entry{key: kInt, value: v}

		i := 0
		for i < len(bottom) && bottom[i].value <= v {
			i++
		}

		if i >= 3 {
			continue
		}

		bottom = append(bottom, entry{})
		copy(bottom[i+1:], bottom[i:])
		bottom[i] = e

		if len(bottom) > 3 {
			bottom = bottom[:3]
		}
	}

	return bottom
}
