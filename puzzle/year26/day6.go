package year26

import (
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

type DaySix struct {
	input string
}

func NewDaySix() *DaySix {
	bytes, _ := os.ReadFile("input/2026/day6.txt")
	input := string(bytes)

	return &DaySix{input}
}

func (d *DaySix) PartOne() int {
	lights := parseLights(d.input)

	corners := []int{}
	sides := []int{}

	for id, connections := range lights {
		switch len(connections) {
		case 2:
			corners = append(corners, id)
			sides = append(sides, id)
		case 3:
			sides = append(sides, id)
		}
	}

	size := int(math.Sqrt(float64(len(lights))))
	middle := size / 2

	grid := make([][]int, size)
	for i := range grid {
		grid[i] = make([]int, size)
	}

	side := tracePath(size-1, corners[0], corners[1], lights, sides)
	if side == nil {
		side = tracePath(size-1, corners[0], corners[2], lights, sides)
	}
	copy(grid[0], side)

	var center int

x_loop:
	for x := 1; x < len(grid); x++ {
		current := grid[x-1][middle]
		previous := grid[max(x-2, 0)][middle]
		previousLeft := grid[max(x-2, 0)][middle-1]
		previousRight := grid[max(x-2, 0)][middle+1]

	connection_loop:
		for connection := range lights[current] {
			if connection == previous || connection == previousLeft || connection == previousRight {
				continue
			}
			for connectionL := range lights[previousLeft] {
				if connection == connectionL {
					grid[x-1][middle-1] = connectionL
					continue connection_loop
				}
			}
			for connectionR := range lights[previousRight] {
				if connection == connectionR {
					grid[x-1][middle+1] = connectionR
					continue connection_loop
				}
			}
			grid[x][middle] = connection
			if x == middle {
				center = connection
				break x_loop
			}
		}
	}

	return center
}

func (d *DaySix) PartTwo() int {
	return 0
}

func parseLights(lightsString string) map[int]map[int]bool {
	lights := map[int]map[int]bool{}

	for line := range strings.SplitSeq(lightsString, "\n") {
		if line == "" {
			continue
		}

		split := strings.Split(line, "-")
		light, _ := strconv.Atoi(split[0])
		if _, exists := lights[light]; !exists {
			lights[light] = map[int]bool{}
		}

		for connString := range strings.SplitSeq(split[1], ",") {
			conn, _ := strconv.Atoi(connString)
			if conns, exists := lights[conn]; exists {
				if _, exists2 := conns[light]; !exists2 {
					conns[light] = true
				}
			} else {
				lights[conn] = map[int]bool{}
				lights[conn][light] = true
			}
			lights[light][conn] = true
		}
	}

	return lights
}

func tracePath(distance int, start int, end int, lights map[int]map[int]bool, possibilities []int) []int {
	branches := map[string]bool{}
	path := []int{start}

	for connection := range lights[start] {
		if !slices.Contains(possibilities, connection) {
			continue
		}
		result := tracePathRecursive(distance, connection, end, lights, path, branches, possibilities)

		if result != nil {
			return result
		}
	}

	return nil
}

func tracePathRecursive(
	distance int,
	start int,
	end int,
	lights map[int]map[int]bool,
	path []int,
	branches map[string]bool,
	possibilities []int,
) []int {
	var newPath []int

	distance -= 1
	newPath = append([]int{}, path...)
	newPath = append(newPath, start)

	if distance == 0 {
		if start == end {
			return newPath
		} else {
			return nil
		}
	} else {
		for connection := range lights[start] {
			if !slices.Contains(possibilities, connection) || slices.Contains(path, connection) {
				continue
			}

			result := tracePathRecursive(distance, connection, end, lights, newPath, branches, possibilities)
			if result != nil {
				return result
			}
		}
	}

	return nil
}
