package screen

import "lowlights/internal/config"

type rgb struct{ r, g, b uint8 }

const (
	clearWhiteEnd  = config.ClearWhiteFrames
	clearToggleEnd = clearWhiteEnd + config.ClearToggleCycleFrames
	clearRedEnd    = clearToggleEnd + config.ClearColorFrames
	clearGreenEnd  = clearRedEnd + config.ClearColorFrames
	clearBlueEnd   = clearGreenEnd + config.ClearColorFrames
)

func clearColor(frame int) rgb {
	const on = config.ClearBright
	switch {
	case frame < clearWhiteEnd:
		return rgb{on, on, on}
	case frame < clearToggleEnd:
		if (frame-clearWhiteEnd)/config.ClearToggleFrames%2 == 0 {
			return rgb{}
		}
		return rgb{on, on, on}
	case frame < clearRedEnd:
		return rgb{on, 0, 0}
	case frame < clearGreenEnd:
		return rgb{0, on, 0}
	default:
		return rgb{0, 0, on}
	}
}

func (m *Manager) drawClearCycle() error {
	c := clearColor(m.clearFrame)
	m.clearFrame = (m.clearFrame + 1) % clearBlueEnd

	if err := m.renderer.SetDrawColor(c.r, c.g, c.b, 255); err != nil {
		return err
	}
	return m.renderer.Clear()
}
