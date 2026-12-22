package main

import (
	"log"
	"runtime"

	"github.com/veandco/go-sdl2/sdl"

	"lowlights/internal/input"
	"lowlights/internal/screen"
)

func init() {
	runtime.LockOSThread()
}

func main() {
	scr, err := screen.New()
	if err != nil {
		log.Fatalf("Failed to initialize screen: %v", err)
	}
	defer scr.Close()

	for {
		for event := sdl.PollEvent(); event != nil; event = sdl.PollEvent() {
			if input.IsQuit(event) {
				return
			}
		}

		if err := scr.Render(); err != nil {
			log.Printf("Render error: %v", err)
		}

		sdl.Delay(screen.FrameDelay())
	}
}
