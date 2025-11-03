package main

import (
	"github.com/faiface/pixel/pixelgl"
	"pingy/display"
	"pingy/gui"
	"sync"
)

func main() {
	pixelgl.Run(runApp)
}

func runApp() {
	var wg sync.WaitGroup

	// Start overlay in the background
	wg.Add(1)
	go func() {
		defer wg.Done()
		display.RunOverlay()
	}()

	// Start GUI in the foreground
	wg.Add(1)
	go func() {
		defer wg.Done()
		gui.RunGUI()
	}()

	wg.Wait()
}
