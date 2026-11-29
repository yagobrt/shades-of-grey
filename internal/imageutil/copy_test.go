package imageutil

import (
	"image"
	"image/color"
	"testing"
)

func TestDuplicateImg(t *testing.T) {
	cases := []struct {
		name   string
		bounds image.Rectangle
		pixels []uint8
	}{
		{
			name:   "empty image",
			bounds: image.Rect(0, 0, 0, 0),
			pixels: []uint8{},
		},
		{
			name:   "non-zero bounds",
			bounds: image.Rect(10, 20, 12, 22),
			pixels: []uint8{10, 20, 30, 40},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			original := image.NewGray(c.bounds)
			i := 0
			for y := c.bounds.Min.Y; y < c.bounds.Max.Y; y++ {
				for x := c.bounds.Min.X; x < c.bounds.Max.X; x++ {
					original.SetGray(x, y, color.Gray{Y: c.pixels[i]})
					i++
				}
			}

			duplicate := DuplicateImg(original)
			if duplicate.Bounds() != original.Bounds() {
				t.Fatalf("expected bounds %v, got %v", original.Bounds(), duplicate.Bounds())
			}

			i = 0
			for y := c.bounds.Min.Y; y < c.bounds.Max.Y; y++ {
				for x := c.bounds.Min.X; x < c.bounds.Max.X; x++ {
					if got, want := duplicate.GrayAt(x, y).Y, c.pixels[i]; got != want {
						t.Errorf("pixel (%d, %d): expected %d, got %d", x, y, want, got)
					}
					i++
				}
			}
		})
	}
}

func TestDuplicateImgSubImage(t *testing.T) {
	parent := image.NewGray(image.Rect(0, 0, 4, 2))
	for y := range 2 {
		for x := range 4 {
			parent.SetGray(x, y, color.Gray{Y: uint8(y*40 + x)})
		}
	}
	subImage := parent.SubImage(image.Rect(1, 0, 3, 2)).(*image.Gray)

	duplicate := DuplicateImg(subImage)

	if duplicate.Bounds() != subImage.Bounds() {
		t.Fatalf("expected bounds %v, got %v", subImage.Bounds(), duplicate.Bounds())
	}
	for y := subImage.Bounds().Min.Y; y < subImage.Bounds().Max.Y; y++ {
		for x := subImage.Bounds().Min.X; x < subImage.Bounds().Max.X; x++ {
			if got, want := duplicate.GrayAt(x, y).Y, subImage.GrayAt(x, y).Y; got != want {
				t.Errorf("pixel (%d, %d): expected %d, got %d", x, y, want, got)
			}
		}
	}

	duplicate.SetGray(1, 0, color.Gray{Y: 255})
	if got := subImage.GrayAt(1, 0).Y; got == 255 {
		t.Errorf("changing duplicate also changed original pixel to %d", got)
	}
}
