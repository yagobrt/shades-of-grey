package algorithms

import (
	// "errors"
	"image"
	"image/color"
	"testing"
)

func TestOrderedDither(t *testing.T) {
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
			expected: []uint8{255, 0, 255, 0, 255, 0, 255, 0, 255},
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
			expected: []uint8{255, 0, 255, 0, 0, 255, 0, 255, 255, 0, 255, 0, 0, 255, 0, 255},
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

			actual := OrderedDither(input)

			if actual.Bounds() != c.bounds {
				t.Fatalf("expected bounds %v, got %v", c.bounds, actual.Bounds())
			}

			i = 0
			for y := c.bounds.Min.Y; y < c.bounds.Max.Y; y++ {
				for x := c.bounds.Min.X; x < c.bounds.Max.X; x++ {
					px := actual.GrayAt(x, y).Y

					if px != c.expected[i] {
						t.Errorf("pixel (%d, %d): expected %d, got %d", x, y, c.expected[i], px)
					}
					i++
				}
			}
		})
	}
}
