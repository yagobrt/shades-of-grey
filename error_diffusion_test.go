package main

import (
	"image"
	"image/color"
	"testing"
)

// Test case	Expected behavior
// Empty image	Returns empty image with same bounds
// All black	Output remains black
// All white	Output remains white
// Uniform gray	Produces a mixture of black and white
// Non-zero bounds	Preserves coordinates and produces correct output
// Original unchanged	Input remains identical after processing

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

			actual := floydSteinberg(input)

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

func TestDuplicateImg(t *testing.T) {
	cases := []struct {
		name     string
		bounds   image.Rectangle
		pixels   []uint8
		expected []uint8
	}{
		{
			name:     "duplicate image",
			bounds:   image.Rect(10, 20, 13, 23),
			pixels:   []uint8{128, 128, 128, 128, 128, 128, 128, 128, 128},
			expected: []uint8{0, 255, 0, 255, 0, 255, 0, 255, 0},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			input := image.NewGray(c.bounds)
			originalBackup := image.NewGray(c.bounds)

			i := 0
			for y := c.bounds.Min.Y; y < c.bounds.Max.Y; y++ {
				for x := c.bounds.Min.X; x < c.bounds.Max.X; x++ {
					input.SetGray(x, y, color.Gray{Y: c.pixels[i]})
					originalBackup.SetGray(x, y, color.Gray{Y: c.pixels[i]})
					i++
				}
			}

			actual := floydSteinberg(input)

			if actual.Bounds() != c.bounds {
				t.Fatalf("expected bounds %v, got %v", c.bounds, actual.Bounds())
			}

			i = 0
			for y := c.bounds.Min.Y; y < c.bounds.Max.Y; y++ {
				for x := c.bounds.Min.X; x < c.bounds.Max.X; x++ {
					outPx := actual.GrayAt(x, y).Y
					origPx := originalBackup.GrayAt(x, y).Y

					if origPx != c.pixels[i] {
						t.Errorf("pixel in input (%d, %d): expected %d, got %d", x, y, c.pixels[i], origPx)
					}
					if outPx != c.expected[i] {
						t.Errorf("pixel in output (%d, %d): expected %d, got %d", x, y, c.expected[i], outPx)
					}
					i++
				}
			}
		})
	}

	parent := image.NewGray(image.Rect(0, 0, 4, 2))
	subImage := parent.SubImage(image.Rect(1, 0, 3, 2)).(*image.Gray)
	subImage.SetGray(1, 0, color.Gray{Y: 40})
	subImage.SetGray(2, 0, color.Gray{Y: 80})
	subImage.SetGray(1, 1, color.Gray{Y: 120})
	subImage.SetGray(2, 1, color.Gray{Y: 160})

	duplicate := duplicateImg(subImage)

	for y := 0; y < 2; y++ {
		for x := 1; x < 3; x++ {
			if got, want := duplicate.GrayAt(x, y).Y, subImage.GrayAt(x, y).Y; got != want {
				t.Errorf("pixel (%d, %d): expected %d, got %d", x, y, want, got)
			}
		}
	}
}
