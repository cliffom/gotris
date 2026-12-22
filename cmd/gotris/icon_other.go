//go:build !darwin

package main

import (
	"bytes"
	"image"
	"image/png"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"golang.org/x/image/draw"
)

func setAppIcon() {
	src, err := png.Decode(bytes.NewReader(iconPNG))
	if err != nil {
		log.Printf("loading Gotris icon: %v", err)
		return
	}
	var icons []image.Image
	for _, size := range []int{256, 48, 32, 16} {
		dst := image.NewRGBA(image.Rect(0, 0, size, size))
		draw.BiLinear.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Src, nil)
		icons = append(icons, dst)
	}
	ebiten.SetWindowIcon(icons)
}
