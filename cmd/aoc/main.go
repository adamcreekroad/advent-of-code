package main

import (
	"fmt"

	"github.com/adamcreekroad/advent-of-code/puzzle"
	"github.com/alecthomas/kong"
)

var cli struct {
	Year int `arg:"year" name:"year" help:"Year"`
	Day  int `arg:"day" name:"day" help:"Day"`
	Part int `arg:"part" name:"part" help:"Part"`
}

func main() {
	kong.Parse(&cli)

	fmt.Printf("Running year %d day %d part %d...\n\n", cli.Year, cli.Day, cli.Part)

	handler := puzzle.NewDay(cli.Year, cli.Day)

	var result int

	if cli.Part == 1 {
		result = handler.PartOne()
	} else {
		result = handler.PartTwo()
	}

	fmt.Println("The result is:", result)
}
