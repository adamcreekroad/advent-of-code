package puzzle

import (
	"github.com/adamcreekroad/advent-of-code/puzzle/year25"
	"github.com/adamcreekroad/advent-of-code/puzzle/year26"
)

type PuzzleYear interface {
	NewDayOne() *Puzzle
}

type Puzzle interface {
	PartOne() int
	PartTwo() int
}

func NewDay(year int, day int) Puzzle {
	var handler Puzzle

	switch year {
	case 2025:
		switch day {
		case 1:
			handler = year25.NewDayOne()
		case 2:
			handler = year25.NewDayTwo()
		case 3:
			handler = year25.NewDayThree()
		case 4:
			handler = year25.NewDayFour()
		case 5:
			handler = year25.NewDayFive()
		default:
			panic("Invalid day provided")
		}
	case 2026:
		switch day {
		case 1:
			handler = year26.NewDayOne()
		case 2:
			handler = year26.NewDayTwo()
		case 3:
			handler = year26.NewDayThree()
		case 5:
			handler = year26.NewDayFive()
		case 6:
			handler = year26.NewDaySix()
		default:
			panic("Invalid day provided")
		}
	default:
		panic("Invalid year provided")
	}

	return handler
}
