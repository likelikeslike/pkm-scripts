package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/likelikeslike/pkm-scripts/internal/pokemon"
)

const helpText = `Description: CLI utility to print out unicode image of a pokemon in your shell

Usage: pkm-scripts [OPTION] [POKEMON NAME]
  -h, --help          Print this help.
  -l, --list          Print list of all pokemon
  -r, --random        Show a random pokemon
  -n, --name NAME     Select pokemon by name
  -s, --shiny         Show shiny version of the pokemon (falls back to normal if unavailable)
  -g, --game GAME     Select a game by game_text, e.g. black-white, scarlet-violet
  -f, --form FORM     Select a form by form_text, e.g. red-party-hat, alola-cap
  -i, --info          Display selected game, form, and shiny metadata
  --no-name           Do not display the pokemon name
  --no-shiny          With --random, only choose normal sprites
  --games             List available games, optionally filtered by --name
  --exclude-games CSV Exclude game_text values, e.g. yellow,gold,red-blue

Examples:
  pkm-scripts --name pikachu
  pkm-scripts --name pikachu --list
  pkm-scripts --name pikachu --game go --form red-party-hat
  pkm-scripts --name pikachu --info
  pkm-scripts --name charizard --shiny
  pkm-scripts --random --shiny
  pkm-scripts --random --no-shiny
  pkm-scripts --games
  pkm-scripts --name pikachu --games
  pkm-scripts --random --no-name
`

func main() {
	helpFlag := flag.Bool("help", false, "Print help")
	hFlag := flag.Bool("h", false, "Print help")
	listFlag := flag.Bool("list", false, "Print list of all pokemon")
	lFlag := flag.Bool("l", false, "Print list of all pokemon")
	randomFlag := flag.Bool("random", false, "Show a random pokemon")
	rFlag := flag.Bool("r", false, "Show a random pokemon")
	nameFlag := flag.String("name", "", "Select pokemon by name")
	nFlag := flag.String("n", "", "Select pokemon by name")
	shinyFlag := flag.Bool("shiny", false, "Show shiny version")
	sFlag := flag.Bool("s", false, "Show shiny version")
	gameFlag := flag.String("game", "", "Select game_text")
	gFlag := flag.String("g", "", "Select game_text")
	formFlag := flag.String("form", "", "Select form_text")
	fFlag := flag.String("f", "", "Select form_text")
	infoFlag := flag.Bool("info", false, "Display selected game, form, and shiny metadata")
	iFlag := flag.Bool("i", false, "Display selected game, form, and shiny metadata")
	noNameFlag := flag.Bool("no-name", false, "Do not display the pokemon name")
	noShinyFlag := flag.Bool("no-shiny", false, "With --random, only choose normal sprites")
	gamesFlag := flag.Bool("games", false, "List available games")
	excludeGamesFlag := flag.String("exclude-games", "", "Comma-separated game_text values to exclude")

	flag.Parse()

	shiny := *shinyFlag || *sFlag
	showInfo := *infoFlag || *iFlag
	showName := !*noNameFlag
	game := *gameFlag
	if game == "" {
		game = *gFlag
	}
	form := *formFlag
	if form == "" {
		form = *fFlag
	}
	excludeGames := parseCSV(*excludeGamesFlag)
	if *helpFlag || *hFlag {
		fmt.Print(helpText)
		return
	}

	pokemonName := *nameFlag
	if pokemonName == "" {
		pokemonName = *nFlag
	}

	if *gamesFlag {
		if err := pokemon.ListGames(pokemonName); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if *randomFlag || *rFlag {
		if err := pokemon.ShowRandomPokemon(pokemon.DisplayOptions{Game: game, Shiny: shiny, RandomShiny: !shiny && !*noShinyFlag, Info: showInfo, ExcludeGames: excludeGames}, showName); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if *noShinyFlag {
		fmt.Fprintln(os.Stderr, "Error: --no-shiny only works with --random")
		os.Exit(1)
	}

	if *listFlag || *lFlag {
		if pokemonName != "" {
			if err := pokemon.ListPokemonVariants(pokemonName); err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}
			return
		}
		if err := pokemon.ListPokemonNames(); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if pokemonName != "" {
		if err := pokemon.ShowPokemonVariant(pokemon.DisplayOptions{
			Name:         pokemonName,
			Game:         game,
			Form:         form,
			Shiny:        shiny,
			Info:         showInfo,
			ExcludeGames: excludeGames,
		}, showName); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if flag.NArg() == 0 {
		fmt.Print(helpText)
		return
	}

	fmt.Fprintln(os.Stderr, "Input error.")
	os.Exit(1)
}

func parseCSV(raw string) []string {
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	values := make([]string, 0, len(parts))
	for _, part := range parts {
		value := strings.TrimSpace(part)
		if value != "" {
			values = append(values, value)
		}
	}
	return values
}
