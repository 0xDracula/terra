package render

import "image/color"

type Image struct {
	W, H int
	Pix []color.RGBA
}

func NewImage(w, h int) *Image {
	return &Image{W: w, H: h, Pix: make([]color.RGBA, w*h)}
}

func (img *Image) At(x, y int) color.RGBA {
	return img.Pix[y*img.W+x]
}

func (img *Image) Set(x, y int, c color.RGBA) {
	img.Pix[y*img.W+x] = c
}
