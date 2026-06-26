package pokemon

import (
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func ShowPokemonVariant(options DisplayOptions, showName bool) error {
	selected, err := getPokemonColorscriptPath(options)
	if err != nil {
		return err
	}

	data, err := readColorscriptFile(selected.Path)
	if err != nil {
		return err
	}

	if showName {
		label := options.Name
		if selected.Shiny {
			label = fmt.Sprintf("%s (shiny)", options.Name)
		}
		fmt.Println(label)
	}
	if options.Info {
		form := selected.FormText
		if form == "" {
			form = "base"
		}
		fmt.Printf("game=%s form=%s shiny=%t\n", selected.GameText, form, selected.Shiny)
	}
	if _, err := os.Stdout.Write(data); err != nil {
		return fmt.Errorf("write colorscript: %w", err)
	}
	return nil
}

func readColorscriptFile(path string) ([]byte, error) {
	cleanPath := strings.TrimPrefix(filepath.ToSlash(path), "/")
	if cleanPath == "" || strings.Contains(cleanPath, "../") || strings.HasPrefix(cleanPath, "..") {
		return nil, fmt.Errorf("invalid colorscript path: %s", path)
	}
	data, err := readCompressedColorscript(cleanPath)
	if err == nil {
		return data, nil
	}

	return nil, fmt.Errorf("read colorscript %s: %w", path, err)
}

func readCompressedColorscript(cleanPath string) ([]byte, error) {
	file, err := colorscriptsFS.Open("data/colorscripts/" + cleanPath + ".gz")
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader, err := gzip.NewReader(file)
	if err != nil {
		return nil, err
	}
	defer reader.Close()

	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}
	return data, nil
}
