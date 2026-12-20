package processor

import (
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/jpeg"
	"os"

	"golang.org/x/image/draw"
)

type ImageProcessor struct{}

type ImageParameters struct {
	Width int `json:"width"`
}

var _ Processor = ImageProcessor{}

func (p ImageProcessor) Process(
	ctx context.Context,
	input string,
	output string,
	parameters json.RawMessage,
) error {

	if err := ctx.Err(); err != nil {
		return err
	}

	var params ImageParameters

	if err := json.Unmarshal(parameters, &params); err != nil {
		return err
	}

	if params.Width <= 0 || params.Width > 8192 {
		return errors.New("invalid image width")
	}

	return ProcessImage(input, output, params.Width)
}

func (p ImageProcessor) Extension() string {
	return ".jpg"
}

func (p ImageProcessor) ContentType() string {
	return "image/jpeg"
}

var ErrInvalidJPEG = errors.New("invalid JPEG image")

func ProcessImage(input, output string, targetWidth int) error {
	file, err := os.Open(input)
	if err != nil {
		return err
	}

	defer file.Close()

	img, err := jpeg.Decode(file)
	if err != nil {
		return ErrInvalidJPEG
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
