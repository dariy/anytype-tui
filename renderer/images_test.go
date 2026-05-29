package renderer

import (
	"image"
	"image/color"
	"testing"
)

func TestRenderANSI(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 10, 10))
	for y := 0; y < 10; y++ {
		for x := 0; x < 10; x++ {
			img.Set(x, y, color.RGBA{uint8(x * 25), uint8(y * 25), 100, 255})
		}
	}

	result := renderANSI(img, 10)
	if result == "" {
		t.Error("renderANSI returned empty string")
	}
	// We can't easily verify the visual output here, but we can check it doesn't crash
	// and contains ANSI escape codes.
	if !contains(result, "\x1b[38;2;") {
		t.Error("result does not contain TrueColor escape codes")
	}
}

func contains(s, substr string) bool {
	for i := 0; i < len(s)-len(substr)+1; i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
