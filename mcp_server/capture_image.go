package main

import (
	"bytes"
	"image"
	"image/draw"
	"image/jpeg"
)

const (
	screenShrink       = 2
	captureJPEGQuality = 85
	rgbaChannels       = 4
)

func shrinkCapture(data []byte) ([]byte, image.Point, error) {
	reader := bytes.NewReader(data)
	frame, err := jpeg.Decode(reader)
	if err != nil {
		return nil, image.Point{}, err
	}

	bounds := frame.Bounds()
	fullRect := image.Rect(0, 0, bounds.Dx(), bounds.Dy())
	full := image.NewRGBA(fullRect)
	draw.Draw(full, fullRect, frame, bounds.Min, draw.Src)

	width := bounds.Dx() / screenShrink
	height := bounds.Dy() / screenShrink
	smallRect := image.Rect(0, 0, width, height)
	small := image.NewRGBA(smallRect)
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			averageBlock(full, small, x, y)
		}
	}

	buffer := &bytes.Buffer{}
	options := &jpeg.Options{Quality: captureJPEGQuality}
	err = jpeg.Encode(buffer, small, options)
	if err != nil {
		return nil, image.Point{}, err
	}
	return buffer.Bytes(), image.Pt(width, height), nil
}

func averageBlock(full *image.RGBA, small *image.RGBA, x int, y int) {
	sums := [rgbaChannels]int{}
	for row := 0; row < screenShrink; row++ {
		offset := full.PixOffset(x*screenShrink, y*screenShrink+row)
		for index := 0; index < screenShrink*rgbaChannels; index++ {
			sums[index%rgbaChannels] += int(full.Pix[offset+index])
		}
	}

	target := small.PixOffset(x, y)
	for channel, sum := range sums {
		small.Pix[target+channel] = uint8(sum / (screenShrink * screenShrink))
	}
}
