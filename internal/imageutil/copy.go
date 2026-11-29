package imageutil

import "image"

// Return a new image with the same content as the original.
func DuplicateImg(original *image.Gray) *image.Gray {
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
