---
title: 流式回复
description: 在接收聊天回复的同时显示公式和图表，不闪现错误。
group: 指南
order: 23
---

接收回复时设置 `Options.Streaming`，并在结束之前隐藏公式的错误：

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

`reply` 是随每段内容增长的字符串 signal，`streaming` 是结束时变为 false 的布尔 signal：

```go
reply := core.NewSignal(cx, "")
streaming := core.NewSignal(cx, true)
```

## 公式

只收到一半的公式不是有效的 TeX。`StreamingFunc` 返回 true 时，只画出能解析的部分，不显示错误。返回 false 后，剩下的错误才显示出来，视图不会重建。

`formula.Plugin()` 会立即显示错误，所以要像上面那样使用自己的插件。

## 图表

`diagram.Plugin()` 不需要设置。有 `StreamingCaret` 时，`mermaid` 代码块在收到结尾的围栏之前显示为代码：

```go
ui.TextView{
	MarkdownFunc:   reply.Get,
	Options:        textview.Options{Streaming: true},
	StreamingCaret: core.Text{Content: "▍"},
	Plugins:        []textview.Plugin{diagram.Plugin()},
}
```

光标跟在文本末尾，所以只在接收回复时显示它。[`examples/diagrams`](../../../examples/diagrams/app.go) 在结束时换成不带光标的视图。
