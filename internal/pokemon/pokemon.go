package pokemon

import (
	"embed"
	"fmt"
	"math/rand"
)

//go:embed data/colorscripts
var colorscriptsFS embed.FS

type DisplayOptions struct {
	Name         string
	Game         string
	Form         string
	Shiny        bool
	RandomShiny  bool
	Info         bool
	ExcludeGames []string
}

type PokemonVariant struct {
	Game      string
	GameText  string
	Form      string
	FormText  string
	HasNormal bool
	HasShiny  bool
}

type PokemonGame struct {
	Game     string
	GameText string
}

type selectedSprite struct {
	GameText string
	FormText string
	Path     string
	Shiny    bool
}

func GetPokemonNames() ([]string, error) {
	if err := initDatabase(); err != nil {
		return nil, err
	}

	rows, err := db.Query("SELECT DISTINCT pokemon_name FROM sprites ORDER BY pokemon_name")
	if err != nil {
		return nil, fmt.Errorf("query pokemon names: %w", err)
	}
	defer rows.Close()

	names := []string{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, fmt.Errorf("scan pokemon name: %w", err)
		}
		names = append(names, name)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate pokemon names: %w", err)
	}

	return names, nil
}

func ListPokemonVariants(name string) error {
	variants, err := GetPokemonVariants(name)
	if err != nil {
		return err
	}
	if len(variants) == 0 {
		return fmt.Errorf("invalid pokemon: %s", name)
	}

	fmt.Printf("Available sprites for %s:\n", name)
	for _, variant := range variants {
		form := variant.FormText
		if form == "" {
			form = "base"
		}
		fmt.Printf("  game=%-28s form=%-28s normal=%t shiny=%t\n", variant.GameText, form, variant.HasNormal, variant.HasShiny)
	}
	return nil
}

func ShowRandomPokemon(options DisplayOptions, showName bool) error {
	names, err := GetPokemonNamesForRandom(options)
	if err != nil {
		return err
	}

	if len(names) == 0 {
		return fmt.Errorf("no pokemon available")
	}

	randomName := names[rand.Intn(len(names))]
	options.Name = randomName
	options.Form = ""
	if options.RandomShiny {
		options.Shiny = rand.Intn(2) == 0
	}
	return ShowPokemonVariant(options, showName)
}

func ListPokemonNames() error {
	names, err := GetPokemonNames()
	if err != nil {
		return err
	}

	for _, name := range names {
		fmt.Println(name)
	}
	return nil
}

func ListGames(name string) error {
	games, err := GetPokemonGames(name)
	if err != nil {
		return err
	}
	if len(games) == 0 {
		return fmt.Errorf("no games available")
	}
	for _, game := range games {
		fmt.Printf("%s\t%s\n", game.GameText, game.Game)
	}
	return nil
}
