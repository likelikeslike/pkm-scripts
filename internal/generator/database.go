package generator

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

func OpenDatabase(dbPath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}
	return db, nil
}

const schemaSQL = `
CREATE TABLE IF NOT EXISTS sprites (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    pokemon_name TEXT NOT NULL,
    game TEXT NOT NULL,
    game_text TEXT NOT NULL,
    form TEXT NOT NULL,
    form_text TEXT NOT NULL,
    labels TEXT NOT NULL,
    shiny BOOLEAN NOT NULL DEFAULT 0,
    colorscript_path TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_sprite_lookup ON sprites(pokemon_name, shiny);
CREATE INDEX IF NOT EXISTS idx_sprite_text_lookup ON sprites(pokemon_name, game_text, form_text, shiny);
`

func CreateComprehensiveDatabase(spritesFile, outputDB string) error {
	outputDir := filepath.Dir(outputDB)
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return fmt.Errorf("create database directory: %w", err)
	}

	tmpFile, err := os.CreateTemp(outputDir, ".pokemon-*.db")
	if err != nil {
		return fmt.Errorf("create temp database: %w", err)
	}
	tmpPath := tmpFile.Name()
	if err := tmpFile.Close(); err != nil {
		return fmt.Errorf("close temp database: %w", err)
	}
	defer os.Remove(tmpPath)

	db, err := sql.Open("sqlite", tmpPath)
	if err != nil {
		return fmt.Errorf("failed to create database: %w", err)
	}
	defer db.Close()

	if _, err := db.Exec(schemaSQL); err != nil {
		return fmt.Errorf("failed to create schema: %w", err)
	}

	count, err := insertSpritesFromJSON(db, spritesFile)
	if err != nil {
		return err
	}

	fmt.Println("Database schema created")
	fmt.Printf("Created sprites database with %d sprites\n", count)
	if err := db.Close(); err != nil {
		return fmt.Errorf("close database: %w", err)
	}
	if err := os.Rename(tmpPath, outputDB); err != nil {
		return fmt.Errorf("replace database: %w", err)
	}
	return nil
}

func insertSpritesFromJSON(db *sql.DB, spritesFile string) (int, error) {
	data, err := os.ReadFile(spritesFile)
	if err != nil {
		return 0, fmt.Errorf("failed to read sprites file: %w", err)
	}

	var sprites []Sprite
	if err := json.Unmarshal(data, &sprites); err != nil {
		return 0, fmt.Errorf("failed to parse sprites JSON: %w", err)
	}

	tx, err := db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT INTO sprites (pokemon_name, game, game_text, form, form_text, labels, shiny, colorscript_path)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()

	for _, sprite := range sprites {
		imagePath, err := SpriteImagePath(sprite)
		if err != nil {
			return 0, err
		}
		gameText, err := SpriteGameText(sprite)
		if err != nil {
			return 0, err
		}
		formText, err := SpriteFormText(sprite)
		if err != nil {
			return 0, err
		}
		labels, err := json.Marshal(sprite.Labels)
		if err != nil {
			return 0, err
		}
		colorscriptPath := SpriteColorscriptPath(imagePath)
		if _, err := stmt.Exec(sprite.PokemonName, sprite.Game, gameText, sprite.Form, formText, string(labels), sprite.Shiny, colorscriptPath); err != nil {
			return 0, err
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return len(sprites), nil
}
