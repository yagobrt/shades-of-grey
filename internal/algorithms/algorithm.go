package algorithms

import (
	"image"
)

type DitherAlgorithm struct {
	Name        string
	Descritpion string
	Callback    func(*image.Gray) *image.Gray
}
