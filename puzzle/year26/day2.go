package year26

import (
	"os"
)

type DayTwo struct {
	input string
}

func NewDayTwo() *DayTwo {
	bytes, _ := os.ReadFile("input/2026/day2.txt")
	input := string(bytes)

	return &DayTwo{input}
}

func (d *DayTwo) PartOne() any {
	position := "r"
	distance := 0
	distanceMap := map[string][6]string{
		"r": {"o", "y", "g", "b", "v", "r"},
		"o": {"y", "g", "b", "v", "r", "o"},
		"y": {"g", "b", "v", "r", "o", "y"},
		"g": {"b", "v", "r", "o", "y", "g"},
		"b": {"v", "r", "o", "y", "g", "b"},
		"v": {"r", "o", "y", "g", "b", "v"},
	}
	for _, c := range d.input {
		nextPosition := string(c)

		distances, ok := distanceMap[position]
		if !ok {
			continue
		}

	distance_check:
		for index, nextLetter := range distances {
			if nextLetter == nextPosition {
				distance += index + 1
				break distance_check
			}
		}

		position = nextPosition
	}
	return distance
}

func (d *DayTwo) PartTwo() any {
	counts := map[string]int{"r": 0, "o": 0, "y": 0, "g": 0, "b": 0, "v": 0}
	for _, char := range d.input {
		letter := string(char)
		if letter == "\n" {
			continue
		}

		counts[letter] += 1
	}

	distance := 0
	for index, letter := range [6]string{"r", "v", "b", "g", "y", "o"} {
		visits, _ := counts[letter]

		if visits > 0 {
			distance += visits * 6
		}

		if index < 5 {
			distance -= 1
		}
	}

	return distance
}
