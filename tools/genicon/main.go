// Command genicon generates a minimal placeholder app icon for Callsmith.
// It produces a 1024x1024 PNG at assets/Icon.png relative to the repo root.
// Run from the repo root: go run ./tools/genicon
//
// This is a development tool only — replace assets/Icon.png with a
// professionally designed icon before a stable release.
package main

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log"
	"os"
)

const (
	size = 1024 // output dimensions in pixels
	out  = "assets/Icon.png"
)

func main() {
	img := image.NewRGBA(image.Rect(0, 0, size, size))

	// Background: dark slate (#1E2A3A)
	bg := color.RGBA{R: 0x1E, G: 0x2A, B: 0x3A, A: 0xFF}
	draw.Draw(img, img.Bounds(), &image.Uniform{bg}, image.Point{}, draw.Src)

	// Accent square: teal (#2DA8A8), centred at 60% of canvas
	accent := color.RGBA{R: 0x2D, G: 0xA8, B: 0xA8, A: 0xFF}
	margin := size / 5
	accentRect := image.Rect(margin, margin, size-margin, size-margin)
	draw.Draw(img, accentRect, &image.Uniform{accent}, image.Point{}, draw.Src)

	// Inner square: background colour, creates a teal frame effect
	inner := size / 4
	innerRect := image.Rect(inner, inner, size-inner, size-inner)
	draw.Draw(img, innerRect, &image.Uniform{bg}, image.Point{}, draw.Src)

	// Write the PNG.
	f, err := os.Create(out)
	if err != nil {
		log.Fatalf("create %s: %v", out, err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		log.Fatalf("encode %s: %v", out, err)
	}
	log.Printf("wrote %s (%dx%d)", out, size, size)
}
