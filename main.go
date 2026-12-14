package main

import (
	"errors"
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

	inputPath := flag.String("input", "", "input image to transform (mandatory)")
	outputPath := flag.String("output", "", "name for the output image (optional)")
	algorithmFlag := flag.String("algorithm", "floyd-steinberg", "algorithm to use")

	if len(os.Args) == 1 {
		return flag.ErrHelp
	}

	flag.Parse()

	// Read input image
	if *inputPath == "" {
		return flag.ErrHelp
	}
	inputImg, err := readImage(*inputPath)
	if err != nil {
		return err
	}

	// Select algorithm
	algrithm, err := getAlgorithm(*algorithmFlag)
	if err != nil {
		return err
	}

	// Convert image
	greyImg := algorithms.Greyscale(inputImg)
	outputImg := algrithm.Callback(greyImg)

	if *outputPath == "" {
		*outputPath = fmt.Sprintf("%v-output.png", time.Now().Format("2006-01-02-150405"))
	}

	// Reencode image as png
	err = savePNG(*outputPath, outputImg)

	return err

}

func main() {
	if err := run(); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			flag.Usage()
			os.Exit(1)
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
