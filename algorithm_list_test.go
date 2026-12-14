package main

import (
	"errors"
	"testing"

	"github.com/yagobrt/shades-of-grey/internal/algorithms"
)

func TestAlgorithmPicker(t *testing.T) {
	cases := []struct {
		name         string
		input        string
		expectedErr  error
		expectedAlgo DitherAlgorithm
	}{
		{
			name:         "empty string",
			input:        "",
			expectedAlgo: DitherAlgorithm{},
			expectedErr:  ErrUnknownAlgorithm,
		},
		{
			name:  "ordered dithering",
			input: "ordered",
			expectedAlgo: DitherAlgorithm{
				Name:        "ordered",
				Description: "Dither the image producing a cross-hatched pattern",
				Callback:    algorithms.OrderedDither,
			},
			expectedErr: nil,
		},
		{
			name:  "floyd-steinberg dithering",
			input: "floyd-steinberg",
			expectedAlgo: DitherAlgorithm{
				Name:        "floyd-steinberg",
				Description: "Dither the image using error diffusion",
				Callback:    algorithms.FloydSteinberg,
			},
			expectedErr: nil,
		},
		{
			name:         "random string",
			input:        "fksajfkjsalf",
			expectedAlgo: DitherAlgorithm{},
			expectedErr:  ErrUnknownAlgorithm,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			actual, err := getAlgorithm(c.input)
			if actual.Description != c.expectedAlgo.Description ||
				actual.Name != c.expectedAlgo.Name {
				t.Fatalf("expected algorithm %v, got %v", c.expectedAlgo.Name, actual.Name)
			}

			if !errors.Is(err, c.expectedErr) {
				t.Fatalf("expected error %v, got %v", c.expectedErr, err)
			}
		})
	}
}
