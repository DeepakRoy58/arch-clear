package ui

import (
	"gioui.org/app"
)

// Window is the main application window for arch-clear.
type Window struct {
	gt *app.Window
}

// NewWindow creates and returns a new arch-clear Gio window.
func NewWindow() *Window {
	return &Window{
		gt: new(app.Window),
	}
}

// Run starts the Gio main loop for the arch-clear window.
func (w *Window) Run() {
	go func() {
		for {
			e := w.gt.Event()
			switch e := e.(type) {
			case app.FrameEvent:
				// Render UI frame
			case *app.ClosingEvent:
				e.Abort()
				return
			}
		}
	}()
	app.Main()
}