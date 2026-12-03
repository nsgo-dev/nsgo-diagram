# NSGo Diagram

English | [简体中文](README.zh-CN.md)

Native Mermaid diagrams for [NSGo](https://github.com/nsgo-dev/nsgo) apps. [limu](https://github.com/firede/limu) reads and lays out every diagram type Pele draws — flowcharts, sequence, class, state and entity relationship diagrams, Gantt charts, pies, mind maps, timelines and more — and this module paints them on a canvas in the platform's font, light or dark as the app shows. Linked items open when pressed, tooltips show while the pointer rests on an item, and a wide flowchart turns to run down when its container is narrow.

## Install

```sh
go get github.com/nsgo-dev/nsgo-diagram
```

## Draw mermaid blocks in a TextView

Give a text view the plugin, and its `mermaid` code blocks draw as diagrams:

```go
import (
	"github.com/nsgo-dev/nsgo/base/textview"

	diagram "github.com/nsgo-dev/nsgo-diagram"
)

textview.TextView{Markdown: source, Plugins: []textview.Plugin{diagram.Plugin()}}
```

The same `Plugins` field works on `ui.TextView`, and `textview.Provide` gives the plugin to every text view below a scope. A block still streaming in shows as code until it is complete, a copy takes its fenced source, and a diagram that fails to parse shows its source.

`diagram.View` shows a diagram anywhere else, laid out to its container's width. Its `Icons` maps Mermaid names such as `"fa:fa-car"` to `*core.SVG` documents, and `Label` overrides what assistive technology reads.

## Follow the ui palette

The diagram package reads no `ui` colors itself. To draw diagrams in your palette, return a `diagram.View` with `ThemeFunc` from a plugin of your own. The function is read as the canvas draws, so a palette or appearance change recolors the diagram in place; colors left zero keep the defaults.

```go
var themedDiagram = textview.Plugin{CodeLanguage: "mermaid", RenderCode: func(cx *core.Scope, code textview.CodeBlock) core.Node {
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
}}

ui.TextView{Markdown: source, Plugins: []textview.Plugin{themedDiagram}}
```

## TSX

Import the `tsx` package for its effect in the Go host, next to NSGo's `tsx/textview` or `tsx/ui`. It registers `Diagram` in the TSX module `nsgo-diagram`, and `go tool nsgo check` writes its types to `.nsgo/types/nsgo-diagram.d.ts`.

```go
import _ "github.com/nsgo-dev/nsgo-diagram/tsx"
```

```tsx
import { TextView } from "nsgo/base";
import { Diagram } from "nsgo-diagram";

<TextView markdown={source}
  plugins={[{ codeLanguage: "mermaid", renderCode: (code) => <Diagram source={code.code} errorClass="font-mono" /> }]} />
```

`Diagram` takes `source`, `fontSize`, a partial `theme` (`DiagramTheme`), `icons`, `accessibilityLabel` and the usual styling props. A sandboxed bundle imports it only when its `tsx.Sandbox` lists `"nsgo-diagram"` in `Modules`.

## Example

[`examples/diagrams`](examples/diagrams) shows a document whose diagrams follow the palette and a chat reply that streams a diagram in:

```sh
go tool nsgo dev examples/diagrams
```

## Development

```sh
go tool nsgo check
go tool nsgo test
```

## License

Apache License 2.0; see [LICENSE](LICENSE) and [NOTICE](NOTICE), which credits limu (MIT).
