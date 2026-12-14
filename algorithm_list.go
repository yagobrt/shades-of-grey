package main

import (
	"errors"
	"image"

	"github.com/yagobrt/shades-of-grey/internal/algorithms"
)

type DitherAlgorithm struct {
	Name        string
	Description string
	Callback    func(*image.Gray) *image.Gray
}

var ErrUnknownAlgorithm = errors.New("unknown algorithm")

var algorithmList = map[string]DitherAlgorithm{
	// "threshold": {
	// 	Descritpion: "threshold dithering",
	// 	Callback:    algorithms.ThresholdDither,
	// },
	"ordered": {
		Name:        "ordered",
		Description: "Dither the image producing a cross-hatched pattern",
		Callback:    algorithms.OrderedDither,
	},
	"floyd-steinberg": {
		Name:        "floyd-steinberg",
		Description: "Dither the image using error diffusion",
		Callback:    algorithms.FloydSteinberg,
	},
}

func getAlgorithm(name string) (DitherAlgorithm, error) {
	algorithm, ok := algorithmList[name]
	if !ok {
		return DitherAlgorithm{}, ErrUnknownAlgorithm
	}

	return algorithm, nil
}
