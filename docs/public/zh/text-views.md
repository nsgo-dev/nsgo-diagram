---
title: 文本视图
description: 在一个或所有文本视图里画出 Markdown 中的公式和 Mermaid 代码块。
group: 指南
order: 20
---

文本视图通过 `Plugins` 绘制公式和图表。`base/textview` 和 `ui` 的文本视图都有这个字段。

```go
import rich "github.com/nsgo-dev/nsgo-rich"

ui.TextView{Markdown: source, Plugins: rich.Plugins()}
```

## 只用一个渲染器

只导入需要的包，应用就只链接那一个渲染器：

```go
import (
	"github.com/nsgo-dev/nsgo/base/textview"

	"github.com/nsgo-dev/nsgo-rich/formula"
)

ui.TextView{Markdown: source, Plugins: []textview.Plugin{formula.Plugin()}}
```

图表用 `diagram.Plugin()`，写法相同。

## 给所有文本视图加插件

`textview.Provide` 把插件交给组件之下的所有文本视图，不必逐个设置：

```go
func Root(cx *core.Scope) core.Node {
	textview.Provide(cx, rich.Plugins()...)
	return Page{}
}
```

文本视图自己的 `Plugins` 优先于这样提供的插件。

## 哪些 Markdown 会画出来

| Markdown | 画成 |
| --- | --- |
| `$…$` 或 `\(…\)` | 行内公式 |
| 单独成行的 `$$` 围栏，或 `\[…\]` | 单独成行的公式，居中 |
| `math` 代码块 | 同上 |
| `mermaid` 代码块 | 图表，居中 |

- “costs $5 and $10” 这样的价格仍是文本。设置 `Options: textview.Options{NoMath: true}` 后，所有美元符号都不作处理。
- 公式或图表仍放不进所在的块时，可以横向滚动。
- 文本视图只读 TeX。Typst 公式用[独立的视图](formulas.md#书写-typst)显示。

## 改变绘制方式

插件就是返回视图的函数，所以可以返回一个带有自己设置的视图。下面的插件用红色标出公式里的错误：

```go
var math = textview.Plugin{RenderMath: func(cx *core.Scope, m textview.Math) core.Node {
	return formula.View{Source: m.TeX, Display: m.Display, ErrorStyle: core.Style{Color: core.RGB(0xd1242f)}}
}}

var diagrams = textview.Plugin{CodeLanguage: "mermaid", RenderCode: func(cx *core.Scope, code textview.CodeBlock) core.Node {
	return diagram.View{Source: code.Code, FontSize: 14}
}}

ui.TextView{Markdown: source, Plugins: []textview.Plugin{math, diagrams}}
```

可用的设置见[公式](formulas.md)和[图表](diagrams.md)。

## 从文本视图复制

设置 `Selectable` 后，复制文本会保留源码：公式是 `$` 或 `$$` 包住的 TeX，图表是带 `mermaid` 围栏的源码。单独复制一个公式时，还会带上 [MathML](formulas.md#复制公式)。
