package main

import (
	"flag"
	"fmt"
	"image"
	"os"
	"time"

	_ "image/jpeg"
	"image/png"

	"github.com/yagobrt/shades-of-grey/internal/algorithms"
)

// Return the contents of the file in imagePath
func readImage(imagePath string) (image.Image, error) {
	imageFile, err := os.Open(imagePath)
	if err != nil {
		return nil, fmt.Errorf("opening image: %w", err)
	}
	defer imageFile.Close()

	img, _, err := image.Decode(imageFile)
	if err != nil {
		return nil, fmt.Errorf("decoding image: %w", err)
	}
	return img, nil
}

// Save an image as PNG
func savePNG(imagePath string, img image.Image) error {
	imageFile, err := os.Create(imagePath)
	if err != nil {
		return fmt.Errorf("opening output file: %w", err)
	}
	defer imageFile.Close()
	err = png.Encode(imageFile, img)

	if err != nil {
		return fmt.Errorf("encoding image: %w", err)
	}
	return nil

}

func run() error {
	if len(os.Args) == 1 {
		return fmt.Errorf("usage: %s -input <filename> [-algorithm <algorithm>] [-output <output>]", os.Args[0])
	}

	inputPath := flag.String("input", "", "input image to transform")
	outputPath := flag.String("output", "", "name for the output image (optional)")
	algorithmFlag := flag.String("algorithm", "floyd-steinberg", "algorithm to use")

	algorithmList := map[string]algorithms.DitherAlgorithm{
		// "threshold": {
		// 	Name:        "threshold dithering",
		// 	Descritpion: "threshold dithering",
		// 	Callback:    algorithms.ThresholdDither,
		// },
		"ordered": {
			Name:        "ordered dithering",
			Descritpion: "Dither the image producing a cross-hatched pattern",
			Callback:    algorithms.OrderedDither,
		},
		"floyd-steinberg": {
			Name:        "floyd-steinberg dithering",
			Descritpion: "Dither the image using error diffusion",
			Callback:    algorithms.FloydSteinberg,
		},
	}

	flag.Parse()

	// Read input image
	inputImg, err := readImage(*inputPath)
	if err != nil {
		return err
	}

	// Convert image
	greyImg := algorithms.Greyscale(inputImg)

	outputImg := algorithmList[*algorithmFlag].Callback(greyImg)

	if *outputPath == "" {
		*outputPath = fmt.Sprintf("%v-output.png", time.Now().Format("2006-01-02-150405"))
	}

	// Reencode image as png
	err = savePNG(*outputPath, outputImg)

	return err

}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
