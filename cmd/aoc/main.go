package main

import (
	"fmt"

	"github.com/adamcreekroad/advent-of-code/puzzle"
	"github.com/alecthomas/kong"
)

var cli struct {
	Run struct {
		Year int `arg:"year" name:"year" help:"Year"`
		Day  int `arg:"day" name:"day" help:"Day"`
		Part int `arg:"part" name:"part" help:"Part"`
	} `cmd:"run" help:"Run solution"`

	Init struct {
		Year int `arg:"year" name:"year" help:"Year"`
		Day  int `arg:"day" name:"day" help:"Day"`
	} `cmd:"init" help:"Initialize files for solution"`
}

func main() {
	ctx := kong.Parse(&cli)

	fmt.Println(ctx.Command())
	switch ctx.Command() {
	case "run <year> <day> <part>":
		fmt.Printf("Running year %d day %d part %d...\n\n", cli.Run.Year, cli.Run.Day, cli.Run.Part)

		handler := puzzle.NewDay(cli.Run.Year, cli.Run.Day)

		var result any

		switch cli.Run.Part {
		case 1:
			result = handler.PartOne()
		case 2:
			result = handler.PartTwo()
		default:
			panic("Invalid part provided")
		}

		fmt.Println("The result is:", result)
	case "init <year> <day>":
		fmt.Printf("Initializing files for year %d day %d...\n\n", cli.Init.Year, cli.Init.Day)

		puzzle.AddDay(cli.Init.Year, cli.Init.Day)
	}
}
