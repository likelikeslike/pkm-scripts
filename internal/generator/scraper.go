package generator

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"

	"golang.org/x/net/html"
)

const (
	pokedexListURL       = "https://pokemondb.net/pokedex/all"
	spritesBaseURL       = "https://pokemondb.net/sprites/%s"
	averageSpritesPerMon = 32
)

var Games = []string{
	"RedBlue",
	"Yellow",
	"Silver",
	"Gold",
	"Crystal",
	"RubySapphire",
	"FireRedLeafGreen",
	"Emerald",
	"DiamondPearl",
	"Platinum",
	"HeartGoldSoulSilver",
	"BlackWhite",
	"XY",
	"Omega RubyAlpha Sapphire",
	"GO",
	"Bank",
	"SunMoon",
	"Ultra SunUltra Moon",
	"SwordShield",
	"ScarletViolet",
}

var validPokemonNameRE = regexp.MustCompile(`^[a-z0-9-]+$`)
var invalidPokemonNames = map[string]bool{
	"national":    true,
	"game":        true,
	"all":         true,
	"generation":  true,
	"type":        true,
	"legendary":   true,
	"mythical":    true,
	"ultra-beast": true,
	"paradox":     true,
	"starter":     true,
}

type Pokemon struct {
	Name      string
	SpriteURL string
}

type Sprite struct {
	PokemonName string   `json:"pokemon_name"`
	Game        string   `json:"game"`
	Form        string   `json:"form"`
	Labels      []string `json:"labels"`
	Shiny       bool     `json:"shiny"`
	ImageURL    string   `json:"image_url"`
}

func getHTML(ctx context.Context, url string) (*html.Node, error) {
	body, err := fetchWithRetry(ctx, url)
	if err != nil {
		return nil, err
	}
	doc, err := html.Parse(strings.NewReader(string(body)))
	if err != nil {
		return nil, fmt.Errorf("failed to parse HTML: %w", err)
	}

	return doc, nil
}

func fetchWithRetry(ctx context.Context, url string) ([]byte, error) {
	var errs []error
	for attempt := 1; attempt <= spriteDownloadAttempts; attempt++ {
		body, err := fetchOnce(ctx, url)
		if err == nil {
			return body, nil
		}
		errs = append(errs, err)
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(time.Duration(attempt) * 250 * time.Millisecond):
		}
	}
	return nil, errors.Join(errs...)
}

func fetchOnce(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	resp, err := generatorHTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch page: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}
	return body, nil
}

func hasClass(n *html.Node, class string) bool {
	for _, attr := range n.Attr {
		if attr.Key == "class" {
			classes := strings.FieldsSeq(attr.Val)
			for c := range classes {
				if c == class {
					return true
				}
			}
		}
	}
	return false
}

func ScrapePokemonListWithWorkers(ctx context.Context, outputFile string, workers int) error {
	if workers < 1 {
		workers = 1
	}
	fmt.Println("Fetching pokemon list from pokemondb.net/pokedex/all...")

	doc, err := getHTML(ctx, pokedexListURL)
	if err != nil {
		return fmt.Errorf("failed to fetch pokedex page: %w", err)
	}

	pokemons := extractPokemons(doc)
	sprites := make([]Sprite, 0, len(pokemons)*averageSpritesPerMon)
	jobs := make(chan Pokemon, len(pokemons))
	type result struct {
		sprites []Sprite
		err     error
	}
	results := make(chan result, len(pokemons))

	for w := 0; w < workers; w++ {
		go func() {
			for pokemon := range jobs {
				spritesForPokemon, err := GetSprites(ctx, pokemon)
				results <- result{sprites: spritesForPokemon, err: err}
			}
		}()
	}

	for _, pokemon := range pokemons {
		jobs <- pokemon
	}
	close(jobs)

	var errs []error
	for range pokemons {
		res := <-results
		if res.err != nil {
			errs = append(errs, res.err)
			continue
		}
		sprites = append(sprites, res.sprites...)
	}
	close(results)
	if len(errs) > 0 {
		return fmt.Errorf("scrape pokemon sprites: %w", errors.Join(errs...))
	}

	file, err := os.Create(outputFile)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(sprites); err != nil {
		return fmt.Errorf("failed to encode sprites to JSON: %w", err)
	}

	fmt.Printf("Scraped %d pokemon sprites to %s\n", len(sprites), outputFile)
	return nil
}

func extractPokemons(n *html.Node) []Pokemon {
	var pokemons []Pokemon
	seen := make(map[string]bool)

	var traverse func(*html.Node)
	traverse = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "a" && hasClass(n, "ent-name") {
			pokemonName := ""
			for _, attr := range n.Attr {
				if attr.Key == "href" && strings.HasPrefix(attr.Val, "/pokedex/") {
					pokemonName = strings.TrimPrefix(attr.Val, "/pokedex/")
					pokemonName = strings.TrimSpace(pokemonName)
					if pokemonName != "" && !seen[pokemonName] && isValidPokemonName(pokemonName) {
						seen[pokemonName] = true
						pokemons = append(pokemons, Pokemon{Name: pokemonName, SpriteURL: fmt.Sprintf(spritesBaseURL, pokemonName)})
					}
				}
			}
		}

		for c := n.FirstChild; c != nil; c = c.NextSibling {
			traverse(c)
		}
	}

	traverse(n)
	return pokemons
}

func isValidPokemonName(name string) bool {
	if invalidPokemonNames[name] {
		return false
	}
	return validPokemonNameRE.MatchString(name)
}

func GetSprites(ctx context.Context, pokemon Pokemon) ([]Sprite, error) {
	doc, err := getHTML(ctx, pokemon.SpriteURL)
	if err != nil {
		return nil, fmt.Errorf("fetch sprite page for %s: %w", pokemon.Name, err)
	}
	var sprites []Sprite
	var traverse func(*html.Node)
	traverse = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "h2" {
			genText := ""
			if n.FirstChild != nil && n.FirstChild.Type == html.TextNode {
				genText = n.FirstChild.Data
			}
			if strings.HasPrefix(genText, "Generation") {
				for c := n.NextSibling; c != nil; c = c.NextSibling {
					if c.Type == html.ElementNode && c.Data == "div" && hasClass(c, "resp-scroll") {
						sprites = append(sprites, extractSpritesFromTable(c, pokemon.Name)...)
						break
					}
				}
			}
		}

		for c := n.FirstChild; c != nil; c = c.NextSibling {
			traverse(c)
		}
	}
	traverse(doc)

	return sprites, nil
}
