package screen

import (
	"fmt"

	"github.com/veandco/go-sdl2/sdl"

	"lowlights/internal/config"
)

type Manager struct {
	window     *sdl.Window
	renderer   *sdl.Renderer
	clearFrame int
}

func New() (*Manager, error) {
	if err := sdl.Init(sdl.INIT_VIDEO | sdl.INIT_EVENTS); err != nil {
		return nil, fmt.Errorf("failed to init SDL: %w", err)
	}

	bounds, err := sdl.GetDisplayBounds(0)
	if err != nil {
		sdl.Quit()
		return nil, fmt.Errorf("failed to get display bounds: %w", err)
	}

	window, err := sdl.CreateWindow(
		"lowlights",
		sdl.WINDOWPOS_UNDEFINED,
		sdl.WINDOWPOS_UNDEFINED,
		bounds.W,
		bounds.H,
		sdl.WINDOW_FULLSCREEN_DESKTOP|sdl.WINDOW_SHOWN|sdl.WINDOW_ALWAYS_ON_TOP,
	)
	if err != nil {
		sdl.Quit()
		return nil, fmt.Errorf("failed to create window: %w", err)
	}

	renderer, err := sdl.CreateRenderer(window, -1, sdl.RENDERER_ACCELERATED)
	if err != nil {
		window.Destroy()
		sdl.Quit()
		return nil, fmt.Errorf("failed to create renderer: %w", err)
	}

	sdl.SetHint(sdl.HINT_GRAB_KEYBOARD, "1")
	window.SetGrab(true)
	window.SetAlwaysOnTop(true)
	window.Raise()
	sdl.ShowCursor(sdl.DISABLE)

	return &Manager{
		window:   window,
		renderer: renderer,
	}, nil
}

func (m *Manager) Render() error {
	m.window.Raise()

	if err := m.drawClearCycle(); err != nil {
		return err
	}

	m.renderer.Present()
	return nil
}

func (m *Manager) Close() {
	if m.renderer != nil {
		m.renderer.Destroy()
	}
	if m.window != nil {
		m.window.Destroy()
	}
	sdl.Quit()
}

func FrameDelay() uint32 {
	return 1000 / config.FPS
}
