package generator

import (
	"compress/gzip"
	"fmt"
	"image"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"

	"github.com/disintegration/imaging"
)

type RGBA struct {
	R, G, B, A uint8
}

const defaultMaxDimension = 15

func SpriteColorscriptPath(imagePath string) string {
	return strings.TrimSuffix(imagePath, filepath.Ext(imagePath)) + ".txt"
}

func GenerateColorscripts(spritesFile, inputDir, outputDir string, withResize, includeShiny bool) error {
	return GenerateColorscriptsWithMaxDim(spritesFile, inputDir, outputDir, withResize, includeShiny, defaultMaxDimension)
}

func GenerateColorscriptsWithMaxDim(spritesFile, inputDir, outputDir string, withResize, includeShiny bool, maxDimension int) error {
	sprites, err := readSpritesFile(spritesFile)
	if err != nil {
		return err
	}
	if !includeShiny {
		sprites = normalSprites(sprites)
	}

	failed := generateColorscriptsParallel(sprites, inputDir, outputDir, withResize, maxDimension)

	fmt.Printf("\nGenerated %d colorscripts", len(sprites)-failed)
	if failed > 0 {
		fmt.Printf(" (%d failed)", failed)
	}
	fmt.Println()

	if failed > 0 {
		return fmt.Errorf("generated %d/%d colorscripts", len(sprites)-failed, len(sprites))
	}
	return nil
}

func generateColorscriptsParallel(sprites []Sprite, inputDir, outputDir string, withResize bool, maxDimension int) int {
	workers := runtime.NumCPU()
	jobs := make(chan int)
	results := make(chan error, len(sprites))
	var wg sync.WaitGroup

	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for index := range jobs {
				results <- generateColorscriptJob(sprites[index], inputDir, outputDir, withResize, maxDimension)
			}
		}()
	}

	for i := range sprites {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	close(results)

	failed := 0
	completed := 0
	for err := range results {
		completed++
		if err != nil {
			fmt.Printf("  Failed: %v\n", err)
			failed++
		}
		if completed%50 == 0 {
			fmt.Printf("[%d/%d] Generated...\n", completed, len(sprites))
		}
	}
	return failed
}

func generateColorscriptJob(sprite Sprite, inputDir, outputDir string, withResize bool, maxDimension int) error {
	imagePath, err := SpriteImagePath(sprite)
	if err != nil {
		return fmt.Errorf("resolve %s: %w", sprite.ImageURL, err)
	}
	colorscriptPath := SpriteColorscriptPath(imagePath)
	if err := generatePokemonArt(filepath.Join(inputDir, imagePath), filepath.Join(outputDir, colorscriptPath+".gz"), withResize, maxDimension); err != nil {
		return fmt.Errorf("generate %s: %w", colorscriptPath, err)
	}
	return nil
}

func generatePokemonArt(imagePath, outputPath string, withResize bool, maxDimension int) error {
	imgFile, err := os.Open(imagePath)
	if err != nil {
		return err
	}
	defer imgFile.Close()

	rawImg, err := png.Decode(imgFile)
	if err != nil {
		return err
	}

	bounds := rawImg.Bounds()
	img := image.NewNRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			img.Set(x, y, rawImg.At(x, y))
		}
	}
	preprocessSpriteImage(img)

	cropped := cropToContent(img)

	if withResize && maxDimension > 0 {
		bounds := cropped.Bounds()
		w, h := bounds.Dx(), bounds.Dy()

		if w > maxDimension || h > maxDimension {
			scaleW := float64(maxDimension) / float64(w)
			scaleH := float64(maxDimension) / float64(h)
			scale := scaleW
			if scaleH < scaleW {
				scale = scaleH
			}
			newW := int(float64(w) * scale)
			newH := int(float64(h) * scale)
			cropped = imaging.Resize(cropped, newW, newH, imaging.NearestNeighbor)
		}
	}

	art := imageToColoredArt(cropped)

	if err := os.MkdirAll(filepath.Dir(outputPath), 0755); err != nil {
		return err
	}
	return writeGzipFile(outputPath, strings.NewReader(art))
}

func writeGzipFile(outputPath string, reader io.Reader) error {
	out, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer out.Close()

	writer, err := gzip.NewWriterLevel(out, gzip.BestCompression)
	if err != nil {
		return err
	}
	if _, err := io.Copy(writer, reader); err != nil {
		writer.Close()
		return err
	}
	return writer.Close()
}

func cropToContent(img image.Image) image.Image {
	bounds := img.Bounds()
	minX, minY := bounds.Max.X, bounds.Max.Y
	maxX, maxY := 0, 0

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			_, _, _, a := img.At(x, y).RGBA()
			if a > 0 {
				if x < minX {
					minX = x
				}
				if x > maxX {
					maxX = x
				}
				if y < minY {
					minY = y
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}

	if minX > maxX || minY > maxY {
		return img
	}

	return subImage(img, image.Rect(minX, minY, maxX+1, maxY+1))
}

func subImage(img image.Image, rect image.Rectangle) image.Image {
	type subImager interface {
		SubImage(r image.Rectangle) image.Image
	}
	if si, ok := img.(subImager); ok {
		return si.SubImage(rect)
	}

	newImg := image.NewRGBA(rect)
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		for x := rect.Min.X; x < rect.Max.X; x++ {
			newImg.Set(x-rect.Min.X, y-rect.Min.Y, img.At(x, y))
		}
	}
	return newImg
}

func imageToColoredArt(img image.Image) string {
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	var art strings.Builder
	art.Grow(height * (width*2 + 20))
	lastColorSet := false
	var lastR, lastG, lastB uint8

	for y := 0; y < height; y++ {
		art.WriteString("\n")

		for x := 0; x < width; x++ {
			r, g, b, a := img.At(x+bounds.Min.X, y+bounds.Min.Y).RGBA()

			r8 := uint8(r >> 8)
			g8 := uint8(g >> 8)
			b8 := uint8(b >> 8)
			a8 := uint8(a >> 8)

			char := " "
			if a8 == 255 {
				char = "█"
			}

			if char == "█" {
				if !lastColorSet || lastR != r8 || lastG != g8 || lastB != b8 {
					writeANSIColor(&art, r8, g8, b8)
					lastColorSet = true
					lastR, lastG, lastB = r8, g8, b8
				}
			}

			for i := 0; i < 2; i++ {
				art.WriteString(char)
			}
		}
	}

	art.WriteString("\033[0m\n")
	return art.String()
}

func writeANSIColor(builder *strings.Builder, r, g, b uint8) {
	builder.WriteString("\033[38;2;")
	builder.WriteString(strconv.Itoa(int(r)))
	builder.WriteByte(';')
	builder.WriteString(strconv.Itoa(int(g)))
	builder.WriteByte(';')
	builder.WriteString(strconv.Itoa(int(b)))
	builder.WriteByte('m')
}
