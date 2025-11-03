package display

import (
	"fmt"
	"github.com/faiface/pixel"
	"github.com/faiface/pixel/pixelgl"
	"github.com/go-gl/glfw/v3.3/glfw"
	"time"
)

func RunOverlay() {
	// ---- Set GLFW window hints before creating the PixelGL window ----
	glfw.WindowHint(glfw.Decorated, glfw.False)             // no border
	glfw.WindowHint(glfw.Floating, glfw.True)               // always on top
	glfw.WindowHint(glfw.TransparentFramebuffer, glfw.True) // transparent window background
	glfw.WindowHint(glfw.Resizable, glfw.False)

	// ---- PixelGL window config ----
	cfg := pixelgl.WindowConfig{
		Title:  "Overlay",
		Bounds: pixel.R(0, 0, 1920, 1080),
		VSync:  true,
	}

	win, err := pixelgl.NewWindow(cfg)
	if err != nil {
		panic(err)
	}

	win.SetCursorDisabled()
	fmt.Println("Overlay running...")

	// ---- Main draw loop ----
	for !win.Closed() {
		win.Clear(colorTransparent())

		// Draw overlay stuff here...
		time.Sleep(time.Millisecond * 16)
		win.Update()
	}
}

func colorTransparent() pixel.RGBA {
	return pixel.RGBA{R: 0, G: 0, B: 0, A: 0}
}
