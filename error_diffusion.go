package main

import (
	"image"
)

func floydSteinberg(img *image.Gray) *image.Gray {
	// Copy original image

	// For each pixel:
	// Get error of applying threshold of 128
	// Distribute error to neighbors (if they exist)

	copyImg := duplicateImg(img)
	bounds := copyImg.Bounds()
	bwImg := image.NewGray(bounds)
	const th uint8 = 128
	var colorErr int

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			pixel := copyImg.GrayAt(x, y)

			neighbors, w := getNeighbors(x, y, bounds)
			if pixel.Y > th {
				bwImg.SetGray(x, y, white)
				colorErr = int(pixel.Y) - int(white.Y)
			} else {
				bwImg.SetGray(x, y, black)
				colorErr = int(pixel.Y) - int(black.Y)
			}

			for idx, p := range neighbors {
				pixel := copyImg.GrayAt(p.X, p.Y)
				pixel.Y = clampError(pixel.Y, colorErr*w[idx]/16)
				copyImg.SetGray(p.X, p.Y, pixel)
			}
		}
	}
	return bwImg
}

func clampError(color uint8, colorErr int) uint8 {
	newColor := int(color) + colorErr

	if newColor > 255 {
		return 255
	}
	if newColor < 0 {
		return 0
	}

	return uint8(newColor)
}

func getNeighbors(x, y int, rect image.Rectangle) ([]image.Point, []int) {
	possible := []image.Point{
		{X: x + 1, Y: y + 0}, // To the right
		{X: x - 1, Y: y + 1}, // left, next row
		{X: x + 0, Y: y + 1}, // bellow, next row
		{X: x + 1, Y: y + 1}, // right, next row
	}

	possibleWeights := []int{
		7, // To the right
		3, // left, next row
		5, // bellow, next row
		1, // right, next row
	}

	neighbors := []image.Point{}
	weights := []int{}

	for idx, p := range possible {
		if rect.Min.X <= p.X && p.X < rect.Max.X &&
			rect.Min.Y <= p.Y && p.Y < rect.Max.Y {
			neighbors = append(neighbors, p)
			weights = append(weights, possibleWeights[idx])
		}
	}

	return neighbors, weights
}

// Return a new image with the same content as the original.
func duplicateImg(original *image.Gray) *image.Gray {
	bounds := original.Bounds()
	newImg := image.NewGray(bounds)
	width := bounds.Dx()

	for y := 0; y < bounds.Dy(); y++ {
		srcStart := y * original.Stride
		dstStart := y * newImg.Stride
		copy(newImg.Pix[dstStart:dstStart+width], original.Pix[srcStart:srcStart+width])
	}
	return newImg
}
