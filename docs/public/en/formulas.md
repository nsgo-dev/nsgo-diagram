---
title: Formulas
description: Show TeX and Typst formulas, set their fonts, copy them and follow the pointer over them.
group: Guides
order: 21
---

`formula.View` shows a formula anywhere in an app. Write the source without its `$`:

```go
import "github.com/nsgo-dev/nsgo-rich/formula"

formula.View{Source: `x = \frac{-b \pm \sqrt{b^2 - 4ac}}{2a}`, Display: true}
```

- `Display` uses larger operators, puts limits above and below, and wraps at relations and operators when too wide.
- `SourceFunc` follows signals.
- For formulas in Markdown, use the plugin in a [text view](text-views.md).

## Write Typst

```go
formula.View{Source: "sum_(k=1)^n k = (n(n+1))/2", Dialect: formula.Typst, Display: true}
```

## Set the size and color

A formula takes the font size and color of the text around it, and follows the user's text size. Set them as on text:

```go
formula.View{Source: "e^{i\\pi} + 1 = 0", Style: core.Style{FontSize: 24, Color: core.RGB(0x3b82f6)}}
```

Colors the formula names itself, as `\color{red}` does, stay.

## Put a formula in a line of text

As a span's attachment, a formula sits on the text's baseline:

```go
core.Text{Style: core.Style{FontSize: 17}, Spans: []core.Span{
	{Content: "The area is "},
	{Attachment: formula.View{Source: `\pi r^2`}},
	{Content: "."},
}}
```

## Use your own fonts

Formulas use New Computer Modern Math. `formula.NewRenderer` makes a renderer with other OpenType fonts:

```go
renderer, err := formula.NewRenderer(formula.Fonts{Math: mathFont, Text: textFont})
if err != nil {
	return err
}

formula.View{Source: "x^2", Renderer: renderer}
ui.TextView{Markdown: source, Plugins: []textview.Plugin{renderer.Plugin()}}
```

- `Math` needs an OpenType `MATH` table. `Text` sets `\text` and `\operatorname`.
- `Fallbacks` cover characters the others lack; the system's fonts cover the rest of the text.
- Make one renderer and share it. Parsing a large font takes about a tenth of a second, so do it off the engine's goroutine.
- Check that the fonts' licenses allow shipping them.

## Copy a formula

Copying a selected formula writes three forms. `formula.Copy` writes them from a button of your own:

```go
ui.Button{Text: "Copy", OnPress: func() { formula.Copy(cx, source, formula.TeX, true) }}
```

| Type | Content |
| --- | --- |
| `text/plain` | The source, between `$` or `$$` when copied from a text view |
| `application/mathml+xml` | Presentation MathML |
| `text/x-tex` or `text/x-typst` | The source |

Where the platform writes only plain text, the copy is the source. `formula.MathML` and `formula.ClipboardItem` return the same content without the clipboard.

## Handle errors

- A part that does not parse is marked in `ErrorStyle`'s color, and the rest still draws.
- A formula that is too large to lay out, or whose font fails to load, shows its source in `ErrorClass` and `ErrorStyle`.
- While the source is still arriving, [hide the errors](streaming.md#formulas) until it ends.

## Set what assistive technology reads

A formula reads as what it says, in English or Chinese: `E = mc^2` is "E equals m c squared". Set `Label` to read something else:

```go
formula.View{Source: "E = mc^2", Label: "Mass–energy equivalence"}
```

## Follow the pointer

`OnHit` tells an editor which part of the source is under the pointer, and the nearest caret:

```go
formula.View{Source: source, OnHit: func(e formula.HitEvent) {
	if e.Phase == formula.HitClick && e.Found {
		selectSource(e.Hit.Source.Start, e.Hit.Source.End)
	}
}}
```

Give `Diagnostics` the problems your editor found, and the event carries those under the pointer.
