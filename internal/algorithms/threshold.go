package algorithms

import (
	"errors"
	"image"
	"image/color"
)

// Threshold dithering

var black = color.Gray{0}
var white = color.Gray{255}

var ErrEmptyImage = errors.New("image is empty")

// Turn white every pixel with brightness above the threshold, turn black the rest
func ThresholdDither(img *image.Gray, threshold uint8) *image.Gray {
	bwImg := image.NewGray(img.Bounds())
	bounds := img.Bounds()

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			pixel := img.GrayAt(x, y)
			if pixel.Y > threshold {
				bwImg.SetGray(x, y, white)
			} else {
				bwImg.SetGray(x, y, black)
			}
		}
	}
	return bwImg
}

// Calculate the threshold for the image based on the average brightness
func MeanThreshold(img *image.Gray) (uint8, error) {
	bounds := img.Bounds()
	sum := 0

	if bounds.Dx() == 0 || bounds.Dy() == 0 {
		return 0, ErrEmptyImage
	}

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			pixel := img.GrayAt(x, y)
			sum += int(pixel.Y)
		}
	}

	mean := uint8(sum / (bounds.Dx() * bounds.Dy()))

	return mean, nil
}
