package generator

import (
	"image"
	"image/color"
)

func preprocessSpriteImage(img *image.NRGBA) {
	bounds := img.Bounds()
	seen := make(map[image.Point]bool, bounds.Dx()*bounds.Dy())
	stack := borderWhitePixels(img)

	for len(stack) > 0 {
		point := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if seen[point] || !point.In(bounds) || !isWhiteBackgroundPixel(img.NRGBAAt(point.X, point.Y)) {
			continue
		}

		seen[point] = true
		img.SetNRGBA(point.X, point.Y, color.NRGBA{})
		stack = append(stack,
			image.Pt(point.X+1, point.Y),
			image.Pt(point.X-1, point.Y),
			image.Pt(point.X, point.Y+1),
			image.Pt(point.X, point.Y-1),
		)
	}
}

func borderWhitePixels(img *image.NRGBA) []image.Point {
	bounds := img.Bounds()
	points := make([]image.Point, 0, bounds.Dx()*2+bounds.Dy()*2)
	for x := bounds.Min.X; x < bounds.Max.X; x++ {
		points = append(points, image.Pt(x, bounds.Min.Y), image.Pt(x, bounds.Max.Y-1))
	}
	for y := bounds.Min.Y + 1; y < bounds.Max.Y-1; y++ {
		points = append(points, image.Pt(bounds.Min.X, y), image.Pt(bounds.Max.X-1, y))
	}
	return points
}

func isWhiteBackgroundPixel(pixel color.NRGBA) bool {
	return pixel.A == 255 && pixel.R >= 248 && pixel.G >= 248 && pixel.B >= 248
}
