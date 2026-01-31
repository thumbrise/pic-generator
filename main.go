package main

import (
	"bench/pic"
	"os"
)

const (
	// Image width
	dx = 256
	// Image height
	dy = 256
	// Output filename
	filename = "out.png"
)

func main() {
	img := pic.GenerateRandom(dx, dy)

	file, err := os.Create(filename)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	pic.Save(img, file)
}
