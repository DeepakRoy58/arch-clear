package ui

import (
	"image/color"

	"gioui.org/app"
	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

// Window is the main application window for arch-clear.
type Window struct {
	gt    *app.Window
	id    string
	theme *material.Theme
	ops   op.Ops
	title widget.Label
	list  widget.List
}

// NewWindow creates and returns a new arch-clear Gio window.
func NewWindow() *Window {
	th := material.NewTheme()
	th.Palette.Bg = color.NRGBA{R: 11, G: 12, B: 14, A: 255}
	th.Palette.Fg = color.NRGBA{R: 232, G: 230, B: 225, A: 255}
	th.Palette.ContrastBg = color.NRGBA{R: 242, G: 181, B: 68, A: 255}
	th.Palette.ContrastFg = color.NRGBA{R: 11, G: 12, B: 14, A: 255}
	return &Window{
		gt:    new(app.Window),
		id:    "arch-clear",
		theme: th,
		list:  widget.List{List: layout.List{Axis: layout.Vertical}},
	}
}

// Run starts the Gio main loop for the arch-clear window.
func (w *Window) Run() {
	w.gt.Option(
		app.Title("arch-clear"),
		app.MinSize(unit.Dp(880), unit.Dp(560)),
		app.Size(unit.Dp(1120), unit.Dp(720)),
	)

	go func() {
		w.run()
	}()
	app.Main()
}

func (w *Window) run() {
	for {
		e := w.gt.Event()
		switch e := e.(type) {
		case app.FrameEvent:
			w.frame(e)
		case *app.ClosingEvent:
			e.Abort()
			return
		}
	}
}

func (w *Window) frame(e app.FrameEvent) {
	gtx := app.NewContext(&w.ops, e)
	paint.Fill(gtx.Ops, color.NRGBA{R: 11, G: 12, B: 14, A: 255})

	layout.Inset{Top: unit.Dp(24), Left: unit.Dp(24), Right: unit.Dp(24), Bottom: unit.Dp(24)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				title := material.Label(w.theme, unit.Sp(28), "arch-clear")
				title.Color = color.NRGBA{R: 232, G: 230, B: 225, A: 255}
				title.Font.Weight = font.SemiBold
				title.Alignment = text.Start
				return title.Layout(gtx)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
		)
	})

	e.Frame(gtx.Ops)
}
