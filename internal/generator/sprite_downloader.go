package generator

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

const (
	spriteDownloadAttempts = 4
	defaultHTTPTimeout     = 30 * time.Second
)

var generatorHTTPClient = &http.Client{Timeout: defaultHTTPTimeout}

func ScrapePokemonImages(spritesFile, outputDir string, includeShiny, skipExisting bool) error {
	sprites, err := readSpritesFile(spritesFile)
	if err != nil {
		return err
	}

	if !includeShiny {
		sprites = normalSprites(sprites)
	}

	fmt.Printf("Downloading %d sprites (using 20 workers)...\n", len(sprites))

	workers := 20
	jobs := make(chan Sprite, len(sprites))
	type result struct {
		path string
		err  error
	}
	results := make(chan result, len(sprites))

	for range workers {
		go func() {
			for sprite := range jobs {
				imagePath, err := SpriteImagePath(sprite)
				res := result{path: imagePath}
				if err != nil {
					res.err = err
					results <- res
					continue
				}
				res.err = downloadSprite(context.Background(), sprite.ImageURL, filepath.Join(outputDir, imagePath), skipExisting)
				results <- res
			}
		}()
	}

	for _, sprite := range sprites {
		jobs <- sprite
	}
	close(jobs)

	success := 0
	failed := 0

	for i := 0; i < len(sprites); i++ {
		res := <-results
		if res.err != nil {
			fmt.Printf("  Failed %s: %v\n", res.path, res.err)
			failed++
		} else {
			success++
		}

		if (i+1)%50 == 0 {
			fmt.Printf("[%d/%d] Downloaded...\n", i+1, len(sprites))
		}
	}
	close(results)

	fmt.Printf("\nDownloaded %d/%d sprites", success, len(sprites))
	if failed > 0 {
		fmt.Printf(" (%d failed)", failed)
	}
	fmt.Println()
	if failed > 0 {
		return fmt.Errorf("downloaded %d/%d sprites", success, len(sprites))
	}

	return nil
}

func readSpritesFile(spritesFile string) ([]Sprite, error) {
	data, err := os.ReadFile(spritesFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read sprites file: %w", err)
	}

	var sprites []Sprite
	if err := json.Unmarshal(data, &sprites); err != nil {
		return nil, fmt.Errorf("failed to parse sprites JSON: %w", err)
	}
	return sprites, nil
}

func normalSprites(sprites []Sprite) []Sprite {
	filtered := make([]Sprite, 0, len(sprites))
	for _, sprite := range sprites {
		if !sprite.Shiny {
			filtered = append(filtered, sprite)
		}
	}
	return filtered
}

func downloadSprite(ctx context.Context, url, outputPath string, skipExisting bool) error {
	if skipExisting {
		if _, err := os.Stat(outputPath); err == nil {
			return nil
		} else if !os.IsNotExist(err) {
			return err
		}
	}

	var errs []error
	for attempt := 1; attempt <= spriteDownloadAttempts; attempt++ {
		if err := downloadSpriteOnce(ctx, url, outputPath); err != nil {
			errs = append(errs, err)
			time.Sleep(time.Duration(attempt) * 250 * time.Millisecond)
			continue
		}
		return nil
	}
	return errors.Join(errs...)
}

func downloadSpriteOnce(ctx context.Context, url, outputPath string) error {
	if err := os.MkdirAll(filepath.Dir(outputPath), 0755); err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := generatorHTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	outFile, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer outFile.Close()

	_, err = io.Copy(outFile, resp.Body)
	return err
}
