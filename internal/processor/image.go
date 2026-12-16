package processor

import (
	"image"
	"image/jpeg"
	"os"

	"golang.org/x/image/draw"
)

func ProcessImage(input, output string, targetWidth int) error {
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
