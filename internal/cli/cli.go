package cli

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Mode    string
	Color   bool
	Big     bool
	First   string
	NameX   string
	NameO   string
	Size    int
	Verbose bool
}

func Parse() Config {
	cfg := Config{
		First: "X",
		Size:  3,
		NameX: "X",
		NameO: "O",
	}

	modeCount := 0

	for i := 1; i < len(os.Args); i++ {
		switch os.Args[i] {
		case "--players":
			cfg.Mode = "players"
			modeCount++
		case "--ai":
			cfg.Mode = "ai"
			modeCount++
		case "--color":
			cfg.Color = true
		case "--big":
			cfg.Big = true
		case "--verbose":
			cfg.Verbose = true
		case "--first":
			i++
			cfg.First = os.Args[i]
		case "--name":
			i++
			parts := strings.Split(os.Args[i], ",")
			cfg.NameX = parts[0]
			cfg.NameO = parts[1]
		case "--size":
			i++
			n, err := strconv.Atoi(os.Args[i])
			if err != nil {
				fmt.Println("Error: --size must be a number")
				os.Exit(1)
			}
			cfg.Size = n
		}
	}

	// Проверка 1 — режим
	if modeCount != 1 {
		fmt.Println("Error: choose exactly one of --players or --ai")
		os.Exit(1)
	}

	// Проверка 2 — --first
	if cfg.First != "X" && cfg.First != "O" {
		fmt.Println("Error: --first must be X or O")
		os.Exit(1)
	}

	// Проверка 3 — --size
	if cfg.Size < 3 {
		fmt.Println("Error: --size must be an integer >= 3")
		os.Exit(1)
	}

	// Проверка 4 — --ai + --size
	if cfg.Mode == "ai" && cfg.Size != 3 {
		fmt.Println("Error: --ai and --size cannot be combined (AI is 3x3 only)")
		os.Exit(1)
	}

	return cfg
}
