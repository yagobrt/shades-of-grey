package algorithms

import "image"

// Ordered Dithering (Bayer)

var bayerMatrix = [4][4]uint8{
	{0, 8, 2, 10},
	{12, 4, 14, 6},
	{3, 11, 1, 9},
	{15, 7, 13, 5},
}

func OrderedDither(img *image.Gray) *image.Gray {
	bounds := img.Bounds()
	bwImg := image.NewGray(bounds)

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			pixel := img.GrayAt(x, y)

			th := matrixThreshold(x, y, bounds)

			if pixel.Y > th {
				bwImg.SetGray(x, y, white)
			} else {
				bwImg.SetGray(x, y, black)
			}
		}
	}
	return bwImg
}

// Returns a threshold value based on a bayer matrix
// T(x,y) = (B[x mod 4,y mod 4] + 0.5) * 16
func matrixThreshold(x, y int, rect image.Rectangle) uint8 {
	imgX := x - rect.Min.X
	idX := imgX % 4
	imgY := y - rect.Min.Y
	idY := imgY % 4
	base := bayerMatrix[idY][idX]
	return base*16 + 8
}
