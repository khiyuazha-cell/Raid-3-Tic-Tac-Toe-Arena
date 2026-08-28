package game

import (
	"fmt"
	"os"

	"github.com/khiyuazha-cell/Raid-3-Tic-Tac-Toe-Arena/internal/ai"
	"github.com/khiyuazha-cell/Raid-3-Tic-Tac-Toe-Arena/internal/board"
	"github.com/khiyuazha-cell/Raid-3-Tic-Tac-Toe-Arena/internal/cli"
)

type Stats struct {
	Games int
	WinsX int
	WinsO int
	Draws int
}

func Run(cfg cli.Config) {
	b := board.New(cfg.Size)
	stats := Stats{}

	for {
		b.Reset()
		current := cfg.First
		playGame(&b, cfg, current, &stats)

		printStats(stats)

		fmt.Print("Play again? (y/n): ")
		var answer string
		fmt.Scan(&answer)
		if answer != "y" {
			break
		}
	}
}

func playGame(b *board.Board, cfg cli.Config, first string, stats *Stats) {
	current := first

	for {
		b.Print()

		var cell int

		if cfg.Mode == "ai" && current == "O" {
			cell = ai.GetMove(*b)
			fmt.Printf("O plays %d\n", cell)
		} else {
			name := cfg.NameX
			if current == "O" {
				name = cfg.NameO
			}
			cell = getInput(b, name, cfg.Size)
		}

		b.Place(cell, current)

		win, _ := b.CheckWin(current)
		if win {
			b.Print()
			name := cfg.NameX
			if current == "O" {
				name = cfg.NameO
			}
			fmt.Printf("%s wins!\n", name)
			if current == "X" {
				stats.WinsX++
			} else {
				stats.WinsO++
			}
			stats.Games++
			return
		}

		if b.IsFull() {
			b.Print()
			fmt.Println("Draw!")
			stats.Draws++
			stats.Games++
			return
		}

		if current == "X" {
			current = "O"
		} else {
			current = "X"
		}
	}
}

func getInput(b *board.Board, name string, size int) int {
	for {
		fmt.Printf("%s move: ", name)
		var cell int
		_, err := fmt.Scan(&cell)
		if err != nil {
			fmt.Printf("Error: enter a number 1-%d\n", size*size)
			var trash string
			fmt.Scan(&trash)
			continue
		}
		if cell < 1 || cell > size*size {
			fmt.Printf("Error: enter a number 1-%d\n", size*size)
			continue
		}
		if b.IsTaken(cell) {
			fmt.Printf("Error: cell %d is taken\n", cell)
			continue
		}
		return cell
	}
}

func printStats(stats Stats) {
	fmt.Println("=== Stats ===")
	fmt.Printf("Games: %d   X: %d   O: %d   Draws: %d\n",
		stats.Games, stats.WinsX, stats.WinsO, stats.Draws)
}

func Exit(stats Stats) {
	printStats(stats)
	os.Exit(0)
}
