package processor

import (
	"errors"
	"math"
)

type Dimensions struct {
	Width  int
	Height int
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
