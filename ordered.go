package main

import "image"

// Ordered Dithering (Bayer)

func orderedDither(img *image.Gray) *image.Gray {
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
	bayerMatrix := [][]uint8{
		{0, 8, 2, 10},
		{12, 4, 14, 6},
		{3, 11, 1, 9},
		{15, 7, 13, 5},
	}

	img_x := x - rect.Bounds().Min.X
	id_x := img_x % 4
	img_y := y - rect.Bounds().Min.Y
	id_y := img_y % 4
	base := bayerMatrix[id_y][id_x]
	return base*16 + 8
}
