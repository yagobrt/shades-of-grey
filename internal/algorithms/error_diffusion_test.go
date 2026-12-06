package algorithms

import (
	"image"
	"image/color"
	"testing"
)

func TestFloydSteinbergDiffusesError(t *testing.T) {
	cases := []struct {
		name     string
		bounds   image.Rectangle
		pixels   []uint8
		expected []uint8
	}{
		{
			name:     "empty image",
			bounds:   image.Rect(0, 0, 0, 0),
			pixels:   []uint8{},
			expected: []uint8{},
		},
		{
			name:     "non-zero bounds",
			bounds:   image.Rect(10, 20, 13, 23),
			pixels:   []uint8{128, 128, 128, 128, 128, 128, 128, 128, 128},
			expected: []uint8{0, 255, 0, 255, 0, 255, 0, 255, 0},
		},
		{
			name:     "black image",
			bounds:   image.Rect(0, 0, 4, 4),
			pixels:   []uint8{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			expected: []uint8{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		},
		{
			name:     "white image",
			bounds:   image.Rect(0, 0, 4, 4),
			pixels:   []uint8{255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255},
			expected: []uint8{255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255},
		},
		{
			name:     "uniform gray image",
			bounds:   image.Rect(0, 0, 4, 4),
			pixels:   []uint8{128, 128, 128, 128, 128, 128, 128, 128, 128, 128, 128, 128, 128, 128, 128, 128},
			expected: []uint8{0, 255, 0, 255, 255, 0, 255, 0, 0, 255, 0, 255, 255, 0, 255, 0},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			input := image.NewGray(c.bounds)

			i := 0
			for y := c.bounds.Min.Y; y < c.bounds.Max.Y; y++ {
				for x := c.bounds.Min.X; x < c.bounds.Max.X; x++ {
					input.SetGray(x, y, color.Gray{Y: c.pixels[i]})
					i++
				}
			}

			actual := FloydSteinberg(input)

			if actual.Bounds() != c.bounds {
				t.Fatalf("expected bounds %v, got %v", c.bounds, actual.Bounds())
			}

			i = 0
			for y := c.bounds.Min.Y; y < c.bounds.Max.Y; y++ {
				for x := c.bounds.Min.X; x < c.bounds.Max.X; x++ {
					px := actual.GrayAt(x, y).Y
					origPx := input.GrayAt(x, y).Y

					if px != c.expected[i] {
						t.Errorf("pixel (%d, %d): expected %d, got %d", x, y, c.expected[i], px)
					}
					if origPx != c.pixels[i] {
						t.Errorf("input pixel (%d, %d) changed: expected %d, got %d", x, y, c.pixels[i], origPx)
					}
					i++
				}
			}
		})
	}
}

func BenchmarkFloydSteinberg(b *testing.B) {
	img := image.NewGray(image.Rect(0, 0, 1920, 1080))

	for b.Loop() {
		FloydSteinberg(img)
	}
}
