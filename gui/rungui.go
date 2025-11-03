package gui

import (
	"github.com/faiface/pixel"
	"github.com/faiface/pixel/pixelgl"
)

func RunGUI() {
	cfg := pixelgl.WindowConfig{
		Title:  "Overlay Config",
		Bounds: pixel.R(100, 100, 400, 300),
		VSync:  true,
	}

	win, err := pixelgl.NewWindow(cfg)
	if err != nil {
		panic(err)
	}

	for !win.Closed() {
		win.Clear(colorRGB(30, 30, 30))
		// Draw simple GUI elements here (buttons, text, etc.)
		win.Update()
	}
}

func colorRGB(r, g, b uint8) pixel.RGBA {
	return pixel.RGB(float64(r)/255, float64(g)/255, float64(b)/255)
}
