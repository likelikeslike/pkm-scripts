package pokemon

import (
	"database/sql"
	"errors"
	"fmt"
	"math/rand"
)

func getPokemonColorscriptPath(options DisplayOptions) (selectedSprite, error) {
	if err := initDatabase(); err != nil {
		return selectedSprite{}, err
	}

	if options.Shiny {
		selected, err := queryPokemonColorscriptPath(options, true)
		if err == nil {
			return selected, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return selectedSprite{}, err
		}
	}

	selected, err := queryPokemonColorscriptPath(options, false)
	if errors.Is(err, sql.ErrNoRows) {
		return selectedSprite{}, fmt.Errorf("invalid pokemon: %s", options.Name)
	}
	if err != nil {
		return selectedSprite{}, err
	}
	return selected, nil
}

func queryPokemonColorscriptPath(options DisplayOptions, shiny bool) (selectedSprite, error) {
	whereSQL, args := spriteLookupWhere(options, shiny)
	countQuery := "SELECT COUNT(*) FROM sprites " + whereSQL
	var count int
	if err := db.QueryRow(countQuery, args...).Scan(&count); err != nil {
		return selectedSprite{}, fmt.Errorf("count sprites for %s: %w", options.Name, err)
	}
	if count == 0 {
		return selectedSprite{}, sql.ErrNoRows
	}

	query := `
		SELECT game_text, form_text, colorscript_path, shiny
		FROM sprites ` + whereSQL + `
		ORDER BY id
		LIMIT 1 OFFSET ?
	`
	args = append(args, rand.Intn(count))
	var selected selectedSprite
	if err := db.QueryRow(query, args...).Scan(&selected.GameText, &selected.FormText, &selected.Path, &selected.Shiny); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return selectedSprite{}, err
		}
		return selectedSprite{}, fmt.Errorf("query sprite for %s: %w", options.Name, err)
	}
	return selected, nil
}

func spriteLookupWhere(options DisplayOptions, shiny bool) (string, []any) {
	query := `WHERE pokemon_name = ? AND shiny = ?`
	args := []any{options.Name, shiny}
	if options.Game != "" {
		query += " AND game_text = ?"
		args = append(args, options.Game)
	}
	if options.Form != "" {
		query += " AND form_text = ?"
		args = append(args, options.Form)
	}
	query, args = appendExcludedGamesPredicate(query, args, options.ExcludeGames)
	return query, args
}

func appendExcludedGamesPredicate(query string, args []any, excluded []string) (string, []any) {
	if len(excluded) == 0 {
		return query, args
	}
	query += " AND game_text NOT IN ("
	for i, game := range excluded {
		if i > 0 {
			query += ","
		}
		query += "?"
		args = append(args, game)
	}
	query += ")"
	return query, args
}

func GetPokemonVariants(name string) ([]PokemonVariant, error) {
	if err := initDatabase(); err != nil {
		return nil, err
	}

	rows, err := db.Query(`
		SELECT game, game_text, form, form_text,
		       MAX(CASE WHEN shiny = 0 THEN 1 ELSE 0 END) AS has_normal,
		       MAX(CASE WHEN shiny = 1 THEN 1 ELSE 0 END) AS has_shiny
		FROM sprites
		WHERE pokemon_name = ?
		GROUP BY game, game_text, form, form_text
		ORDER BY game_text, form_text
	`, name)
	if err != nil {
		return nil, fmt.Errorf("query variants for %s: %w", name, err)
	}
	defer rows.Close()

	variants := []PokemonVariant{}
	for rows.Next() {
		var variant PokemonVariant
		if err := rows.Scan(&variant.Game, &variant.GameText, &variant.Form, &variant.FormText, &variant.HasNormal, &variant.HasShiny); err != nil {
			return nil, fmt.Errorf("scan variant for %s: %w", name, err)
		}
		variants = append(variants, variant)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate variants for %s: %w", name, err)
	}
	return variants, nil
}

func GetPokemonGames(name string) ([]PokemonGame, error) {
	if err := initDatabase(); err != nil {
		return nil, err
	}
	query := `SELECT DISTINCT game, game_text FROM sprites`
	args := []any{}
	if name != "" {
		query += ` WHERE pokemon_name = ?`
		args = append(args, name)
	}
	query += ` ORDER BY game_text`

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("query games: %w", err)
	}
	defer rows.Close()

	games := []PokemonGame{}
	for rows.Next() {
		var game PokemonGame
		if err := rows.Scan(&game.Game, &game.GameText); err != nil {
			return nil, fmt.Errorf("scan game: %w", err)
		}
		games = append(games, game)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate games: %w", err)
	}
	return games, nil
}

func GetPokemonNamesForRandom(options DisplayOptions) ([]string, error) {
	if err := initDatabase(); err != nil {
		return nil, err
	}

	query := `WHERE (? = '' OR game_text = ?)`
	args := []any{options.Game, options.Game}
	query, args = appendExcludedGamesPredicate(query, args, options.ExcludeGames)
	rows, err := db.Query("SELECT DISTINCT pokemon_name FROM sprites "+query+" ORDER BY pokemon_name", args...)
	if err != nil {
		return nil, fmt.Errorf("query random pokemon names: %w", err)
	}
	defer rows.Close()

	names := []string{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, fmt.Errorf("scan random pokemon name: %w", err)
		}
		names = append(names, name)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate random pokemon names: %w", err)
	}
	return names, nil
}
