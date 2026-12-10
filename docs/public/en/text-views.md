---
title: Text views
description: Draw the formulas and Mermaid blocks of Markdown in one text view or in all of them.
group: Guides
order: 20
---

A text view draws formulas and diagrams through its `Plugins`. `base/textview` and `ui` have the same field.

```go
import rich "github.com/nsgo-dev/nsgo-rich"

ui.TextView{Markdown: source, Plugins: rich.Plugins()}
```

## Use one renderer

Import only the package you need, and the app links only that renderer:

```go
import (
	"github.com/nsgo-dev/nsgo/base/textview"

	"github.com/nsgo-dev/nsgo-rich/formula"
)

ui.TextView{Markdown: source, Plugins: []textview.Plugin{formula.Plugin()}}
```

`diagram.Plugin()` does the same for diagrams.

## Give plugins to every text view

`textview.Provide` gives plugins to all text views below a component, so each need not name them:

```go
func Root(cx *core.Scope) core.Node {
	textview.Provide(cx, rich.Plugins()...)
	return Page{}
}
```

A text view's own `Plugins` come before the provided ones.

## What Markdown is drawn

| Markdown | Drawn as |
| --- | --- |
| `$…$` or `\(…\)` | A formula in the line |
| `$$` fences on lines of their own, or `\[…\]` | A formula on its own line, centered |
| A code block in `math` | The same |
| A code block in `mermaid` | A diagram, centered |

- Prices such as "costs $5 and $10" stay text. Set `Options: textview.Options{NoMath: true}` to leave every dollar alone.
- A formula or diagram that still does not fit its block scrolls sideways.
- Text views read TeX only. Show Typst with a [view of its own](formulas.md#write-typst).

## Change how they are drawn

A plugin is a function that returns a view, so return one with your own settings. This one draws red where a formula has errors:

```go
var math = textview.Plugin{RenderMath: func(cx *core.Scope, m textview.Math) core.Node {
	return formula.View{Source: m.TeX, Display: m.Display, ErrorStyle: core.Style{Color: core.RGB(0xd1242f)}}
}}

var diagrams = textview.Plugin{CodeLanguage: "mermaid", RenderCode: func(cx *core.Scope, code textview.CodeBlock) core.Node {
	return diagram.View{Source: code.Code, FontSize: 14}
}}

ui.TextView{Markdown: source, Plugins: []textview.Plugin{math, diagrams}}
```

The settings are in [Formulas](formulas.md) and [Diagrams](diagrams.md).

## Copy from a text view

With `Selectable`, a copy of the text keeps the source: TeX between `$` or `$$`, and a diagram between its `mermaid` fences. A formula copied alone also carries [MathML](formulas.md#copy-a-formula).
