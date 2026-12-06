package algorithms

import (
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestThresholdDither(t *testing.T) {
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
			bounds:   image.Rect(10, 20, 13, 21),
			pixels:   []uint8{50, 128, 200},
			expected: []uint8{0, 0, 255},
		},
		{
			name:     "basic image",
			bounds:   image.Rect(0, 0, 3, 1),
			pixels:   []uint8{50, 128, 200},
			expected: []uint8{0, 0, 255},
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

			actual := ThresholdDither(input, 128)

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

func TestMeanThreshold(t *testing.T) {
	cases := []struct {
		name        string
		bounds      image.Rectangle
		pixels      []uint8
		expectedTh  uint8
		expectedErr error
	}{
		{
			name:        "empty image",
			bounds:      image.Rect(0, 0, 0, 0),
			pixels:      []uint8{},
			expectedTh:  0,
			expectedErr: ErrEmptyImage,
		},
		{
			name:        "non-zero bounds",
			bounds:      image.Rect(10, 20, 13, 21),
			pixels:      []uint8{50, 125, 200},
			expectedTh:  125,
			expectedErr: nil,
		},
		{
			name:        "basic image",
			bounds:      image.Rect(0, 0, 2, 2),
			pixels:      []uint8{0, 100, 150, 250},
			expectedTh:  125,
			expectedErr: nil,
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

			actual, err := MeanThreshold(input)

			if actual != c.expectedTh {
				t.Fatalf("expected threshold %v, got %v", c.expectedTh, actual)
			}
			if !errors.Is(err, c.expectedErr) {
				t.Fatalf("expected error %v, got %v", c.expectedErr, err)
			}
		})
	}

}
