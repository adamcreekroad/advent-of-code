package year26

import (
	"fmt"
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

func (d *DaySix) PartOne() any {
	grid, _ := buildGrid(d.input)
	size := len(grid[0])

	return grid[size/2][size/2]
}

func (d *DaySix) PartTwo() any {
	coord := d.PartTwoCoord(2026, 20, 26)

	return fmt.Sprintf("%d,%d", coord[0], coord[1])
}

// example scenario has a different offset and expected coordinate, expose this for test suite
func (d *DaySix) PartTwoCoord(light int, offsetX int, offsetY int) [2]int {
	grid, coords := buildGrid(d.input)
	size := len(grid[0])

outer:
	for range 4 {
		rotateGrid(size, grid, coords)

		for range 4 {
			flipGrid(size, grid, coords, "x")

			if coords[1][0] > coords[2][0] &&
				coords[1][0] < coords[3][0] &&
				coords[3][1] >= coords[1][1] &&
				coords[3][1] < coords[2][1] {
				break outer
			}
		}
	}

	for x, column := range grid {
		for y, light := range column {
			coords[light] = [2]int{x + offsetX, y + offsetY}
		}
	}

	return coords[light]
}

func buildGrid(input string) ([][]int, map[int][2]int) {
	coords := make(map[int][2]int)

	lights := parseLights(input)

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

	grid := make([][]int, size)
	for i := range grid {
		grid[i] = make([]int, size)
	}

	side := tracePath(size-1, corners[0], corners[1], lights, sides)
	if side == nil {
		side = tracePath(size-1, corners[0], corners[2], lights, sides)
	}
	copy(grid[0], side)

	var current int
	var previous int
	var previousLeft *int
	var previousRight *int

	for x := range len(grid) {
		for y, light := range grid[x] {
			if x == 0 {
				coords[light] = [2]int{x, y}
				continue
			}
			current = grid[x-1][y]
			previous = grid[max(x-2, 0)][y]
			if y > 0 {
				previousLeft = &grid[max(x-2, 0)][y-1]
			} else {
				previousLeft = nil
			}
			if y < size-1 {
				previousRight = &grid[max(x-2, 0)][y+1]
			} else {
				previousRight = nil
			}

		connection_loop:
			for connection := range lights[current] {
				if connection == previous ||
					(previousLeft != nil && connection == *previousLeft) ||
					(previousRight != nil && connection == *previousRight) {
					continue
				}

				if previousLeft != nil {
					for connectionL := range lights[*previousLeft] {
						if connection == connectionL {
							grid[x-1][y-1] = connectionL
							coords[connectionL] = [2]int{x - 1, y - 1}
							continue connection_loop
						}
					}
				}
				if previousRight != nil {
					for connectionR := range lights[*previousRight] {
						if connection == connectionR {
							grid[x-1][y+1] = connectionR
							coords[connectionR] = [2]int{x - 1, y + 1}
							continue connection_loop
						}
					}
				}
				grid[x][y] = connection
				coords[connection] = [2]int{x, y}
			}
		}
	}

	return grid, coords
}

func rotateGrid(size int, grid [][]int, coords map[int][2]int) {
	for light, coord := range coords {
		x := coord[1]
		y := size - 1 - coord[0]

		grid[x][y] = light
		coords[light] = [2]int{x, y}
	}
}

func flipGrid(size int, grid [][]int, coords map[int][2]int, axis string) {
	for light, coord := range coords {
		x := coord[0]
		y := coord[1]

		switch axis {
		case "x":
			x = size - 1 - x
		case "y":
			y = size - 1 - y
		}

		grid[x][y] = light
		coords[light] = [2]int{x, y}
	}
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
