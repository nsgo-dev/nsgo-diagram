# NSGo Rich

English | [简体中文](README.zh-CN.md)

Native rich-content rendering plugins for [NSGo](https://github.com/nsgo-dev/nsgo) apps:

- **Math formulas (`formula`)**: [Untie](https://github.com/caelyreth/untie) lays out TeX and Typst formulas, drawn on a canvas in New Computer Modern Math, inline on their text's baseline or as display formulas of their own. Formulas follow the text's size and color, wrap a display formula that is too wide at its relations and operators, read to assistive technology in English or Chinese, and copy as TeX and Presentation MathML.
- **Mermaid diagrams (`diagram`)**: [limu](https://github.com/firede/limu) reads and lays out every diagram type Pele draws — flowcharts, sequence, class, state and entity relationship diagrams, Gantt charts, pies, mind maps, timelines and more — painted on a canvas in the platform's font, light or dark as the app shows. Linked items open when pressed, tooltips show while the pointer rests on an item, and a wide flowchart turns to run down when its container is narrow.

## Install

```sh
go get github.com/nsgo-dev/nsgo-rich
```

### Link isolation

`formula` and `diagram` do not import each other, so your app links only the renderer you import:

- Import `github.com/nsgo-dev/nsgo-rich` (the root `rich` package) when you want **both** plugins.
- Import `github.com/nsgo-dev/nsgo-rich/formula` alone to link Untie and the embedded 1.4 MB math font without `limu`.
- Import `github.com/nsgo-dev/nsgo-rich/diagram` alone to link `limu` without Untie or the math font.

## Use in a TextView

Pass `rich.Plugins()` to enable both math formulas (`$…$`, `$$…$$`, `\(…\)`, `\[…\]`) and `mermaid` code blocks:

```go
import (
	"github.com/nsgo-dev/nsgo/base/textview"

	rich "github.com/nsgo-dev/nsgo-rich"
)

textview.TextView{Markdown: source, Plugins: rich.Plugins()}
```

Or import only the renderer you need:

```go
import (
	"github.com/nsgo-dev/nsgo/base/textview"

	"github.com/nsgo-dev/nsgo-rich/diagram"
	"github.com/nsgo-dev/nsgo-rich/formula"
)

textview.TextView{Markdown: source, Plugins: []textview.Plugin{formula.Plugin()}}
textview.TextView{Markdown: source, Plugins: []textview.Plugin{diagram.Plugin()}}
```

The same `Plugins` field works on `ui.TextView`, and `textview.Provide` gives plugins to every text view below a scope. A mermaid block still streaming in shows as code until it is complete, a copy takes its fenced source, and a diagram that fails to parse shows its source.

`formula.Plugin()` uses the default renderer; `formula.NewRenderer(formula.Fonts{…})` creates one with your own math, text and fallback fonts, and its `Plugin()` method typesets with them.

## Standalone views

- **`formula.View`** shows a formula anywhere: `Source` in `Dialect` (`formula.TeX` or `formula.Typst`), and `Display` for a formula on a line of its own.
- **`diagram.View`** shows a diagram anywhere, laid out to its container's width. Its `Icons` maps Mermaid names such as `"fa:fa-car"` to `*core.SVG` documents, and `Label` overrides what assistive technology reads.

## Follow the ui palette

The `diagram` package reads no `ui` colors itself. To draw diagrams in your palette, return a `diagram.View` with `ThemeFunc` from a plugin of your own. The function is read as the canvas draws, so a palette or appearance change recolors the diagram in place; colors left zero keep the defaults.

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

## Streaming replies

While a reply streams in, a formula's source is often incomplete. Give `formula.View` a `StreamingFunc` and it shows what parses so far without marking what has yet to arrive as errors; once the function reports false, any error left shows, without rebuilding the view:

```go
streamingMath := textview.Plugin{RenderMath: func(cx *core.Scope, m textview.Math) core.Node {
	return formula.View{Source: m.TeX, Display: m.Display, StreamingFunc: streaming.Get}
}}

ui.TextView{MarkdownFunc: reply.Get, Options: textview.Options{Streaming: true}, Plugins: []textview.Plugin{streamingMath}}
```

## Copy formulas as MathML and TeX

Selecting a formula in a selectable text view and copying it writes its TeX between `$` or `$$` as plain text, Presentation MathML (`application/mathml+xml`) and its source (`text/x-tex`). Copy one yourself with `formula.Copy(cx, source, dialect, display)`, which writes `text/x-typst` for Typst; `formula.MathML` and `formula.ClipboardItem` give the same representations without the clipboard. Where the platform writes only plain text, the copy is the source.

## TSX

Import a `tsx` package for its effect in the Go host, next to NSGo's `tsx/textview` or `tsx/ui`. Both components register into the unified TSX module `"nsgo-rich"`, and `go tool nsgo check` writes `.nsgo/types/nsgo-rich.d.ts` with only the components your host registered:

```go
// Register both Formula and Diagram:
import _ "github.com/nsgo-dev/nsgo-rich/tsx"

// Or register only what your app uses:
// import _ "github.com/nsgo-dev/nsgo-rich/formula/tsx"
// import _ "github.com/nsgo-dev/nsgo-rich/diagram/tsx"
```

```tsx
import { TextView } from "nsgo/base";
import { Diagram, Formula } from "nsgo-rich";

<TextView
  markdown={source}
  plugins={[
    { renderMath: (math) => <Formula source={math.tex} display={math.display} /> },
    { codeLanguage: "mermaid", renderCode: (code) => <Diagram source={code.code} errorClass="font-mono" /> },
  ]}
/>
```

- `Formula` takes `source`, `dialect` (`"tex"` or `"typst"`, `FormulaDialect`), `display`, `streaming`, `accessibilityLabel` and the usual styling props; it uses the default renderer.
- `Diagram` takes `source`, `fontSize`, a partial `theme` (`DiagramTheme`), `icons`, `accessibilityLabel` and the usual styling props.
- A sandboxed bundle imports from `"nsgo-rich"` only when its `tsx.Sandbox` lists `"nsgo-rich"` in `Modules`.

## Platforms

| Platform | How formulas & diagrams run | Checked by CI |
| --- | --- | --- |
| macOS, Windows, Linux | In the app; formula font parsed off the main thread | Tests on macOS, headless and native |
| iOS, iPadOS, Android | In the app, as on desktops | Vetted |
| watchOS | In the app, drawn through the SwiftUI and Core Graphics canvas host | Vetted |
| Web | Diagrams in-page; formulas in a dedicated Web Worker (`nsgo-worker.js`, written next to the app by the nsgo tool), or in-page where the browser has no `Worker` | Tests in Chrome |
| HarmonyOS, WeChat mini programs | In the app's own WebAssembly instance | Vetted |

On the web the formula worker reuses the page's compiled Wasm module, so it fetches and compiles nothing again; a page that loads the app from another origin starts it from a `Blob` instead. Until the font has loaded, a formula is an empty em square.

## Examples

- [`examples/formulas`](examples/formulas): inline and display formulas, a Typst formula copied as MathML, and a chat reply that streams formulas in.
- [`examples/diagrams`](examples/diagrams): a document whose diagrams follow the `ui` palette, and a chat reply that streams a diagram in.

```sh
go tool nsgo dev examples/formulas
go tool nsgo dev examples/diagrams
```

## Development

```sh
go tool nsgo check
go tool nsgo test
go tool nsgo test -target macos
go tool nsgo test -target web
go tool nsgo check -target all
```

## License

Apache License 2.0; see [LICENSE](LICENSE) and [NOTICE](NOTICE), which credits Untie (MIT or Apache 2.0) and its MyGo adapter, limu (MIT) and Pele (MIT), and New Computer Modern Math under the GUST Font License ([formula/fonts/LICENSE](formula/fonts/LICENSE)).
