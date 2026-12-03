package year26

import (
	"os"
	"strings"
)

type DayThree struct {
	input string
}

func NewDayThree() *DayThree {
	bytes, _ := os.ReadFile("input/2026/day3.txt")
	input := string(bytes)

	return &DayThree{input}
}

const treeRune = 35

func (d *DayThree) PartOne() int {
	squares := 0

	matrix := buildMatrix(d.input)

	for y, row := range matrix {
		for x, a := range row {
			if !a {
				continue
			}

			for x2 := x + 1; x2 < len(row); x2++ {
				y2 := y + (x2 - x)

				if y2 >= len(matrix) {
					continue
				}

				if matrix[y][x2] && matrix[y2][x2] && matrix[y2][x] {
					squares++
				}
			}
		}
	}

	return squares
}

func (d *DayThree) PartTwo() int {
	squares := 0

	matrix := buildMatrix(d.input)

	for y, row := range matrix {
		for x, a := range row {
			if !a {
				continue
			}

			for y2 := y; y2 < len(matrix); y2++ {
				for x2 := x + 1; x2 < len(row); x2++ {
					if !matrix[y2][x2] {
						continue
					}
					ty := y2 - y
					tx := x2 - x
					x3 := x2 - ty
					y3 := y2 + tx
					x4 := x - ty
					y4 := y + tx

					if y3 >= len(matrix) || x4 < 0 {
						continue
					}

					if matrix[y3][x3] && matrix[y4][x4] {
						squares++
					}

				}
			}
		}
	}

	return squares
}

func buildMatrix(input string) [][]bool {
	matrix := [][]bool{}

	for gridRow := range strings.SplitSeq(input, "\n") {
		if gridRow == "" {
			continue
		}
		row := []bool{}

		for _, char := range gridRow {
			if char == treeRune {
				row = append(row, true)
			} else {
				row = append(row, false)
			}
		}

		matrix = append(matrix, row)
	}

	return matrix
}
