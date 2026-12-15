package main

import (
	"errors"
	"fmt"
	"golang.org/x/image/draw"
	"image"
	"image/jpeg"
	"math"
	"os"
	"strconv"
)

type Dimensions struct {
	Width  int
	Height int
}

func main() {
	if len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "Usage: taskflow <input> <output> <width>")
		os.Exit(1)
	}

	input := os.Args[1]
	output := os.Args[2]

	targetWidth, err := strconv.Atoi(os.Args[3])
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error: width must be an integer")
		os.Exit(1)
	}

	err = processImage(input, output, targetWidth)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}

	fmt.Println("Image resized successfully!")
}

func (d Dimensions) AspectRatio() (float64, error) {
	if d.Width <= 0 || d.Height <= 0 {
		return 0, errors.New("width and height must be positive")
	}
	return float64(d.Width) / float64(d.Height), nil
}

func (d Dimensions) Resize(targetWidth int) (Dimensions, error) {
	if targetWidth <= 0 {
		return Dimensions{}, errors.New("invalid target width")
	}
	aspect, err := d.AspectRatio()
	if err != nil {
		return Dimensions{}, err
	}

	return Dimensions{
		Width:  targetWidth,
		Height: int(math.Round(float64(targetWidth) / aspect)),
	}, nil
}

func processImage(input, output string, targetWidth int) error {
	file, err := os.Open(input)
	if err != nil {
		return err
	}

	defer file.Close()

	img, err := jpeg.Decode(file)
	if err != nil {
		return err
	}

	originalDimensions := Dimensions{
		Width:  img.Bounds().Dx(),
		Height: img.Bounds().Dy(),
	}

	resized, err := originalDimensions.Resize(targetWidth)
	if err != nil {
		return err
	}

	destination := image.NewRGBA(
		image.Rect(0, 0, resized.Width, resized.Height),
	)

	draw.CatmullRom.Scale(
		destination,
		destination.Bounds(),
		img,
		img.Bounds(),
		draw.Src,
		nil,
	)

	out, err := os.Create(output)
	if err != nil {
		return err
	}

	err = jpeg.Encode(out, destination, &jpeg.Options{Quality: 90})
	closeErr := out.Close()

	if err != nil {
		return err
	}

	return closeErr
}
