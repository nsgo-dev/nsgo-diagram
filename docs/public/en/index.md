---
title: Introduction
description: What NSGo Rich draws, how it fits into an NSGo app and where to start.
order: 1
---

NSGo Rich draws math formulas and Mermaid diagrams in [NSGo](https://nsgo.dev/) apps. Pass its plugins to a text view, and the formulas and `mermaid` code blocks of its Markdown are drawn:

```go
textview.TextView{Markdown: source, Plugins: rich.Plugins()}
```

Both are drawn on NSGo's own canvas, with no web view and no JavaScript.

## What it draws

- **[Formulas](formulas.md)** in TeX or Typst, in the size and color of the text around them. Assistive technology reads them, and they copy as TeX and MathML.
- **[Diagrams](diagrams.md)** of every type [Pele](https://github.com/obsidianmd/pele), the Obsidian team's Mermaid renderer, draws. They fit their container, follow light and dark, and open links.

## Choose a package

`formula` and `diagram` never import each other, so an app links only the renderer it imports.

| Import | Gives | Links |
| --- | --- | --- |
| `github.com/nsgo-dev/nsgo-rich` | Both plugins | Both renderers |
| `github.com/nsgo-dev/nsgo-rich/formula` | Formulas | [Untie](https://github.com/caelyreth/untie) and a 1.4 MB math font |
| `github.com/nsgo-dev/nsgo-rich/diagram` | Diagrams | [limu](https://github.com/firede/limu) |

Each has a `tsx` package beside it for [TSX apps](tsx.md).

## Where to start

1. [Get started](getting-started.md): add the module and build a small app that draws a formula and a diagram.
2. [Text views](text-views.md): give plugins to one text view or to all of them.
3. [Formulas](formulas.md) and [Diagrams](diagrams.md): show them outside a text view, and change their fonts, colors and icons.
4. [Streaming replies](streaming.md): show a chat reply as it arrives.
5. [TSX](tsx.md): use both from TSX.
6. [Platforms](platforms.md): what runs where.

The [Go reference](https://pkg.go.dev/github.com/nsgo-dev/nsgo-rich) lists every type and field.
