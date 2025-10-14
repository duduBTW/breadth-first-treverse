package main

import (
	"bytes"
	"image"
	_ "image/jpeg" // import image formats you might fetch
	_ "image/png"
	"io"
	"log"
	"net/http"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func FetchRemoteImage(url string) *rl.Texture2D {
	resp, err := http.Get(url)
	if err != nil {
		log.Fatalf("failed to fetch image: %v", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatalf("failed to read image data: %v", err)
	}

	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		log.Fatalf("failed to decode image: %v", err)
	}

	rlImg := rl.NewImageFromImage(img)

	texture := rl.LoadTextureFromImage(rlImg)
	rl.UnloadImage(rlImg)
	return &texture
}
