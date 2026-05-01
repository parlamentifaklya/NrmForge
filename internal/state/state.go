package state

import "image"

type AppState struct {
	Img image.Image
	Height *image.RGBA
	Normal *image.RGBA
	Strength float64
}