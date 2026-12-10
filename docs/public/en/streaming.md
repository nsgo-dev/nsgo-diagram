---
title: Streaming replies
description: Show formulas and diagrams in a chat reply while it arrives, without flashing errors.
group: Guides
order: 23
---

Set `Options.Streaming` while a reply arrives, and turn off a formula's errors until it ends:

```go
streamingMath := textview.Plugin{RenderMath: func(cx *core.Scope, m textview.Math) core.Node {
	return formula.View{Source: m.TeX, Display: m.Display, StreamingFunc: streaming.Get}
}}

ui.TextView{
	MarkdownFunc: reply.Get,
	Options:      textview.Options{Streaming: true},
	Plugins:      []textview.Plugin{streamingMath, diagram.Plugin()},
}
```

`reply` is a string signal that grows with each piece, and `streaming` a bool signal that turns false at the end:

```go
reply := core.NewSignal(cx, "")
streaming := core.NewSignal(cx, true)
```

## Formulas

A formula cut off halfway is not valid TeX. While `StreamingFunc` reports true, the part that parses is drawn and the errors stay hidden. Once it reports false, any error left shows, without rebuilding the view.

`formula.Plugin()` shows errors at once, so use a plugin of your own as above.

## Diagrams

`diagram.Plugin()` needs no setting. With a `StreamingCaret`, a `mermaid` block shows as code until its closing fence arrives:

```go
ui.TextView{
	MarkdownFunc:   reply.Get,
	Options:        textview.Options{Streaming: true},
	StreamingCaret: core.Text{Content: "▍"},
	Plugins:        []textview.Plugin{diagram.Plugin()},
}
```

The caret follows the end of the text, so show it only while the reply arrives. [`examples/diagrams`](../../../examples/diagrams/app.go) switches to a view without one at the end.
