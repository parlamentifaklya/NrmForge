package imageproc

import (
	"image"
	"image/color"
	"math"
)

func Luminance(c color.Color) float64 {
	r, g, b, _ := c.RGBA()
	return 0.2126*float64(r)/65535.0 + 0.7152*float64(g)/65535.0 + 0.0722*float64(b)/65535.0
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func Height(img image.Image) *image.RGBA {
	b := img.Bounds()
	out := image.NewRGBA(b)

	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			v := uint8(Luminance(img.At(x, y)) * 255)
			out.Set(x, y, color.RGBA{v, v, v, 255})
		}
	}

	return out
}

func NormalFromHeight(img image.Image, strength float64) *image.RGBA {
	b := img.Bounds()
	w, h := b.Max.X, b.Max.Y

	hmap := make([][]float64, h)
	for y := 0; y < h; y++ {
		hmap[y] = make([]float64, w)
		for x := 0; x < w; x++ {
			hmap[y][x] = Luminance(img.At(x, y))
		}
	}

	out := image.NewRGBA(b)

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			x0, x1 := clamp(x-1, 0, w-1), clamp(x+1, 0, w-1)
			y0, y1 := clamp(y-1, 0, h-1), clamp(y+1, 0, h-1)

			dx := (hmap[y0][x1] + 2*hmap[y][x1] + hmap[y1][x1]) -
				(hmap[y0][x0] + 2*hmap[y][x0] + hmap[y1][x0])
			dy := (hmap[y1][x0] + 2*hmap[y1][x] + hmap[y1][x1]) -
				(hmap[y0][x0] + 2*hmap[y0][x] + hmap[y0][x1])

			nx := -dx * strength
			ny := -dy * strength
			nz := 1.0

			mag := math.Sqrt(nx*nx + ny*ny + nz*nz)
			nx /= mag
			ny /= mag
			nz /= mag

			out.Set(x, y, color.RGBA{
				uint8((nx*0.5 + 0.5) * 255),
				uint8((ny*0.5 + 0.5) * 255),
				uint8((nz*0.5 + 0.5) * 255),
				255,
			})
		}
	}

	return out
}