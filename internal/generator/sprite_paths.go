package generator

import (
	"fmt"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
)

var spritePathSegmentRE = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

func SpriteImagePath(sprite Sprite) (string, error) {
	gameText, variant, slug, err := spriteURLParts(sprite.ImageURL)
	if err != nil {
		return "", err
	}
	formText, err := SpriteFormText(sprite)
	if err != nil {
		return "", err
	}
	suffix, err := spriteVariantSuffix(variant)
	if err != nil {
		return "", err
	}
	filename := sprite.PokemonName
	if filename == "" {
		filename = slug
	}
	if formText != "" {
		filename += "-" + formText
	}
	filename += suffix + ".png"
	return filepath.ToSlash(filepath.Join("data", gameText, filename)), nil
}

func SpriteGameText(sprite Sprite) (string, error) {
	gameText, _, _, err := spriteURLParts(sprite.ImageURL)
	return gameText, err
}

func SpriteFormText(sprite Sprite) (string, error) {
	return formTextFromSprite(sprite)
}

func spriteURLParts(imageURL string) (string, string, string, error) {
	parsed, err := url.Parse(imageURL)
	if err != nil {
		return "", "", "", fmt.Errorf("invalid sprite URL %q: %w", imageURL, err)
	}

	parts := strings.Split(strings.Trim(parsed.Path, "/"), "/")
	if len(parts) < 4 || parts[0] != "sprites" {
		return "", "", "", fmt.Errorf("invalid sprite URL path: %s", parsed.Path)
	}
	if !spritePathSegmentRE.MatchString(parts[1]) {
		return "", "", "", fmt.Errorf("invalid sprite game path: %s", parts[1])
	}

	variantIndex := 2
	if parts[2] == "dex" {
		variantIndex = 3
	}
	if len(parts) != variantIndex+2 {
		return "", "", "", fmt.Errorf("invalid sprite URL path: %s", parsed.Path)
	}

	slug := strings.TrimSuffix(filepath.Base(parsed.Path), filepath.Ext(parsed.Path))
	if !spritePathSegmentRE.MatchString(slug) {
		return "", "", "", fmt.Errorf("invalid sprite filename: %s", slug)
	}
	return parts[1], parts[variantIndex], slug, nil
}

func spriteVariantSuffix(variant string) (string, error) {
	switch variant {
	case "normal", "icon":
		return "-n", nil
	case "shiny":
		return "-s", nil
	case "back-normal":
		return "-bk-n", nil
	case "back-shiny":
		return "-bk-s", nil
	default:
		return "", fmt.Errorf("unsupported sprite variant: %s", variant)
	}
}

func formTextFromSprite(sprite Sprite) (string, error) {
	_, _, slug, err := spriteURLParts(sprite.ImageURL)
	if err != nil {
		return "", err
	}
	if sprite.PokemonName == "" || slug == sprite.PokemonName {
		return "", nil
	}
	return strings.TrimPrefix(slug, sprite.PokemonName+"-"), nil
}
