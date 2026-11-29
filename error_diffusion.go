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

			if pixel.Y > th {
				bwImg.SetGray(x, y, white)
				colorErr = int(pixel.Y) - int(white.Y)
			} else {
				bwImg.SetGray(x, y, black)
				colorErr = int(pixel.Y) - int(black.Y)
			}

			if x+1 < bounds.Max.X {
				pixel := copyImg.GrayAt(x+1, y)
				pixel.Y = clampError(pixel.Y, colorErr*7/16)
				copyImg.SetGray(x+1, y, pixel)
			}
			// Next row
			if y+1 < bounds.Max.Y {
				// Below
				pixel := copyImg.GrayAt(x, y+1)
				pixel.Y = clampError(pixel.Y, colorErr*5/16)
				copyImg.SetGray(x, y+1, pixel)

				// To the left
				if bounds.Min.X <= x-1 {
					pixel := copyImg.GrayAt(x-1, y+1)
					pixel.Y = clampError(pixel.Y, colorErr*3/16)
					copyImg.SetGray(x-1, y+1, pixel)
				}

				// To the right
				if x+1 < bounds.Max.X {
					pixel := copyImg.GrayAt(x+1, y+1)
					pixel.Y = clampError(pixel.Y, colorErr*1/16)
					copyImg.SetGray(x+1, y+1, pixel)
				}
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
