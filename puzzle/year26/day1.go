package year26

import (
	"os"
	"sort"
	"strconv"
	"strings"
)

type DayOne struct {
	input string
}

func NewDayOne() *DayOne {
	bytes, _ := os.ReadFile("input/2026/day1.txt")
	input := string(bytes)

	return &DayOne{input}
}

func (d *DayOne) PartOne() int {
	ids := parseIds(d.input)

	return ids[len(ids)-1] * ids[len(ids)-2] * ids[len(ids)-3]
}

func (d *DayOne) PartTwo() int {
	ids := parseIds(d.input)

	return ids[0] * ids[1] * ids[2]
}

func parseIds(input string) []int {
	ids := []int{}
	id_map := map[int]int{}

	for id_str := range strings.SplitSeq(input, "\n") {
		id, err := strconv.Atoi(id_str)
		if err != nil {
			continue
		}

		count, exists := id_map[id]

		if exists {
			id_map[id] = count + 1
		} else {
			ids = append(ids, id)
			id_map[id] = 1
		}
	}

	sort.SliceStable(ids, func(i, j int) bool {
		return id_map[ids[i]] < id_map[ids[j]]
	})

	return ids
}
