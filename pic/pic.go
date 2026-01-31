package pic

import (
	"image"
	"image/color"
	"image/png"
	"io"
)

func generateGrayPoints(dx, dy int) [][]uint8 {
	var result = make([][]uint8, dy, dy)
	for y := range result {
		result[y] = make([]uint8, dx, dx)
		for x := range result[y] {
			v := (x ^ y) / 3 * (x + y*3)
			result[y][x] = uint8(v)
		}
	}

	return result
}
func GenerateRandom(dx, dy int) image.Image {
	data := generateGrayPoints(dx, dy)

	height := len(data)
	width := len(data[0])

	img := image.NewRGBA(image.Rect(0, 0, width, height))
	pix := img.Pix

	for y := 0; y < height; y++ {
		rowOffset := y * img.Stride
		for x := 0; x < width; x++ {
			pix[rowOffset+x] = data[y][x]
		}
	}

	const darkenFactor = 0.5
	for y := 0; y < dy; y++ {
		for x := 0; x < dx; x++ {
			grayValue := data[y][x]
			grayValue = uint8(float64(grayValue) * darkenFactor)
			rgba := color.RGBA{
				R: grayValue / 3,
				G: grayValue,
				B: grayValue / 3,
				A: 255,
			}
			img.SetRGBA(x, y, rgba)
		}
	}

	return img
}

func Save(m image.Image, out io.Writer) {
	encoder := &png.Encoder{
		CompressionLevel: png.BestCompression,
	}

	err := encoder.Encode(out, m)
	if err != nil {
		panic(err)
	}
}
