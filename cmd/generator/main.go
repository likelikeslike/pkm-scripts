package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/likelikeslike/pkm-scripts/internal/generator"
)

const helpText = `Pokemon Colorscripts Generator

Usage:
  generator list [options]         - Scrape sprite metadata from pokemondb.net
  generator database [options]     - Create SQLite database from sprite metadata
  generator scrape [options]       - Download pokemon sprite images (normal + shiny)
  generator generate [options]     - Generate colorscripts from images

List options:
  -output string   Output file for sprite metadata (default: sprites.json)
  -workers int     Concurrent workers for sprite metadata scraping (default: 20)

Database options:
  -sprites string  Path to sprite metadata JSON (default: sprites.json)
  -output string   Output database file (default: pokemon.db)

Scrape options:
  -sprites string  Path to sprite metadata JSON (default: sprites.json)
  -output string   Directory to save images (default: images)
  -shiny bool      Also download shiny sprites (default: true)
  -skip-existing   Skip sprites already present on disk (default: true)
Generate options:
  -sprites string  Path to sprite metadata JSON (default: sprites.json)
  -input string    Directory containing images (default: images)
  -output string   Directory to save colorscripts (default: colorscripts)
  -resize bool     Resize large images (default: true)
  -max-dim int     Maximum sprite dimension after resize (default: 20)
  -shiny bool      Also generate shiny colorscripts (default: true)

Workflow (Basic):
  1. generator list                    # Get sprite metadata from pokemondb.net
  2. generator database                # Create database from sprites.json
  3. generator scrape --shiny          # Download normal + shiny sprites
  4. generator generate --shiny        # Convert to colorscripts
`

func main() {
	listCmd := flag.NewFlagSet("list", flag.ExitOnError)
	listOutput := listCmd.String("output", "sprites.json", "Output file for sprite metadata")
	listWorkers := listCmd.Int("workers", 20, "Concurrent workers for sprite metadata scraping")

	databaseCmd := flag.NewFlagSet("database", flag.ExitOnError)
	databaseSpritesFile := databaseCmd.String("sprites", "sprites.json", "Path to sprite metadata JSON")
	databaseOutput := databaseCmd.String("output", "pokemon.db", "Output database file")

	scrapeCmd := flag.NewFlagSet("scrape", flag.ExitOnError)
	scrapeSpritesFile := scrapeCmd.String("sprites", "sprites.json", "Path to sprite metadata JSON")
	scrapeOutputDir := scrapeCmd.String("output", "images", "Directory to save downloaded images")
	scrapeShiny := scrapeCmd.Bool("shiny", true, "Also download shiny sprites")
	scrapeSkipExisting := scrapeCmd.Bool("skip-existing", true, "Skip sprites already present on disk")

	generateCmd := flag.NewFlagSet("generate", flag.ExitOnError)
	generateSpritesFile := generateCmd.String("sprites", "sprites.json", "Path to sprite metadata JSON")
	generateInputDir := generateCmd.String("input", "images", "Directory containing pokemon images")
	generateOutputDir := generateCmd.String("output", "colorscripts", "Directory to save generated colorscripts")
	generateResize := generateCmd.Bool("resize", true, "Resize large images")
	generateMaxDim := generateCmd.Int("max-dim", 20, "Maximum sprite dimension after resize")
	generateShiny := generateCmd.Bool("shiny", true, "Also generate shiny colorscripts")

	if len(os.Args) < 2 {
		fmt.Printf(helpText)
		os.Exit(1)
	}

	switch os.Args[1] {
	case "list":
		listCmd.Parse(os.Args[2:])
		if err := generator.ScrapePokemonListWithWorkers(context.Background(), *listOutput, *listWorkers); err != nil {
			fmt.Fprintf(os.Stderr, "Error fetching pokemon list: %v\n", err)
			os.Exit(1)
		}

	case "scrape":
		scrapeCmd.Parse(os.Args[2:])
		if err := generator.ScrapePokemonImages(*scrapeSpritesFile, *scrapeOutputDir, *scrapeShiny, *scrapeSkipExisting); err != nil {
			fmt.Fprintf(os.Stderr, "Error scraping images: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Successfully scraped all pokemon images!")

	case "database":
		databaseCmd.Parse(os.Args[2:])
		if err := generator.CreateComprehensiveDatabase(*databaseSpritesFile, *databaseOutput); err != nil {
			fmt.Fprintf(os.Stderr, "Error creating database: %v\n", err)
			os.Exit(1)
		}

	case "generate":
		generateCmd.Parse(os.Args[2:])
		if err := generator.GenerateColorscriptsWithMaxDim(*generateSpritesFile, *generateInputDir, *generateOutputDir, *generateResize, *generateShiny, *generateMaxDim); err != nil {
			fmt.Fprintf(os.Stderr, "Error generating colorscripts: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Successfully generated all colorscripts!")

	default:
		fmt.Printf(helpText)
		os.Exit(1)
	}
}
