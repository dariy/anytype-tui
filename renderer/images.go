package renderer

import (
	"bytes"
	"fmt"
	"image"
	"image/color/palette"
	"image/draw"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	_ "golang.org/x/image/webp"
	"os"
	"strings"

	"github.com/BourgeoisBear/rasterm"
	xdraw "golang.org/x/image/draw"
)

// RenderImage reads an image from path, resizes it to fit width (keeping aspect ratio),
// and returns terminal escape sequences for rendering it.
func RenderImage(path string, width int) string {
	f, err := os.Open(path)
	if err != nil {
		return "[error opening image]"
	}
	defer f.Close()

	img, _, err := image.Decode(f)
	if err != nil {
		return "[error decoding image]"
	}

	// Try high-resolution graphics protocols first (Kitty, Sixel).
	var buf bytes.Buffer
	if rasterm.IsKittyCapable() {
		// For Kitty, we resize to a reasonable pixel width.
		targetWidth := width * 10
		if targetWidth > 800 {
			targetWidth = 800
		}
		img = resizeImage(img, targetWidth)
		err = rasterm.KittyWriteImage(&buf, img, rasterm.KittyImgOpts{})
	} else if ok, _ := rasterm.IsSixelCapable(); ok {
		targetWidth := width * 10
		if targetWidth > 800 {
			targetWidth = 800
		}
		img = resizeImage(img, targetWidth)
		// Sixel requires paletted image.
		bounds := img.Bounds()
		palettedImg := image.NewPaletted(bounds, palette.Plan9)
		draw.Draw(palettedImg, bounds, img, bounds.Min, draw.Over)
		err = rasterm.SixelWriteImage(&buf, palettedImg)
	}

	if err == nil && buf.Len() > 0 {
		bounds := img.Bounds()
		rows := (bounds.Dy() * width) / bounds.Dx() / 2
		if rows < 1 {
			rows = 1
		}
		return buf.String() + strings.Repeat("\n", rows)
	}

	// Fallback to ANSI half-blocks if no high-res graphics protocol supported.
	return renderANSI(img, width)
}

func resizeImage(img image.Image, targetWidth int) image.Image {
	bounds := img.Bounds()
	imgWidth := bounds.Dx()
	imgHeight := bounds.Dy()

	if imgWidth <= targetWidth {
		return img
	}

	newHeight := (targetWidth * imgHeight) / imgWidth
	newImg := image.NewRGBA(image.Rect(0, 0, targetWidth, newHeight))
	xdraw.NearestNeighbor.Scale(newImg, newImg.Bounds(), img, img.Bounds(), xdraw.Over, nil)
	return newImg
}

func renderANSI(img image.Image, width int) string {
	bounds := img.Bounds()
	imgWidth := bounds.Dx()
	imgHeight := bounds.Dy()

	// Each character is 1 width, but 2 vertical pixels (half-blocks).
	targetWidth := width
	targetHeight := (width * imgHeight) / imgWidth
	if targetHeight < 1 {
		targetHeight = 1
	}

	resizedImg := image.NewRGBA(image.Rect(0, 0, targetWidth, targetHeight))
	xdraw.BiLinear.Scale(resizedImg, resizedImg.Bounds(), img, img.Bounds(), xdraw.Over, nil)

	var buf strings.Builder
	for y := 0; y < targetHeight; y += 2 {
		for x := 0; x < targetWidth; x++ {
			topColor := resizedImg.At(x, y)
			tr, tg, tb, _ := topColor.RGBA()

			var br, bg, bb uint32
			if y+1 < targetHeight {
				bottomColor := resizedImg.At(x, y+1)
				br, bg, bb, _ = bottomColor.RGBA()
			}

			tr >>= 8
			tg >>= 8
			tb >>= 8
			br >>= 8
			bg >>= 8
			bb >>= 8

			fmt.Fprintf(&buf, "\x1b[38;2;%d;%d;%dm\x1b[48;2;%d;%d;%dm▀", tr, tg, tb, br, bg, bb)
		}
		if y+2 < targetHeight {
			buf.WriteString("\x1b[0m\n")
		} else {
			buf.WriteString("\x1b[0m")
		}
	}

	return buf.String()
}

