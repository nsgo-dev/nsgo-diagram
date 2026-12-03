package main

import (
	"github.com/nsgo-dev/nsgo/base/textview"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"

	diagram "github.com/nsgo-dev/nsgo-diagram"
)

// themedDiagram draws a text view's mermaid blocks in ui's palette where the view is. The mapping belongs to the app: the diagram package reads no ui colors itself.
var themedDiagram = textview.Plugin{CodeLanguage: "mermaid", RenderCode: renderThemedDiagram}

func renderThemedDiagram(cx *core.Scope, code textview.CodeBlock) core.Node {
	colors := ui.ColorsOf(cx)
	return diagram.View{Source: code.Code, ErrorStyle: core.Style{FontFamily: core.FontMonospace}, ThemeFunc: func() *diagram.Theme {
		c := colors.Now()
		return &diagram.Theme{
			Background: c.Inset, Text: c.Text, Muted: c.Muted, Line: c.Border,
			Surface: c.Surface, SurfaceAlt: c.Raised, Border: c.Border,
			Accent: c.Accent, Critical: c.Danger,
			Series: [8]core.Color{c.Accent, c.Up, c.Warn, c.Danger, c.Info, c.Muted, c.AccentFill, c.Down},
			Radius: float32(ui.RadiusControl), StrokeWidth: 1,
		}
	}}
}

// warmTheme is the default theme with a warm light palette, which the palette button swaps in to show diagrams recoloring in place.
func warmTheme() *core.Theme {
	t := core.DefaultTheme()
	t.Light.Text, t.Light.Surface, t.Light.Border = core.RGB(0x6f2841), core.RGB(0xf7dbc0), core.RGB(0x8f5620)
	t.Light.Accent, t.Light.Success = core.RGB(0xb4462b), core.RGB(0x8e6221)
	return t
}
