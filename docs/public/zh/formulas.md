---
title: 公式
description: 显示 TeX 和 Typst 公式，设置字体，复制公式，以及响应公式上的指针。
group: 指南
order: 21
---

`formula.View` 可以在应用的任意位置显示公式。源码不带 `$`：

```go
import "github.com/nsgo-dev/nsgo-rich/formula"

formula.View{Source: `x = \frac{-b \pm \sqrt{b^2 - 4ac}}{2a}`, Display: true}
```

- `Display` 使用较大的运算符，把上下限放在运算符的上方和下方，过宽时在关系符和运算符处换行。
- `SourceFunc` 跟随 signal。
- Markdown 里的公式用[文本视图](text-views.md)的插件。

## 书写 Typst

```go
formula.View{Source: "sum_(k=1)^n k = (n(n+1))/2", Dialect: formula.Typst, Display: true}
```

## 设置字号和颜色

公式使用周围文本的字号和颜色，并跟随用户的文字大小。设置方法与文本相同：

```go
formula.View{Source: "e^{i\\pi} + 1 = 0", Style: core.Style{FontSize: 24, Color: core.RGB(0x3b82f6)}}
```

公式自己指定的颜色（如 `\color{red}`）保持不变。

## 把公式放进一行文本

作为 span 的 `Attachment` 时，公式落在文本的基线上：

```go
core.Text{Style: core.Style{FontSize: 17}, Spans: []core.Span{
	{Content: "The area is "},
	{Attachment: formula.View{Source: `\pi r^2`}},
	{Content: "."},
}}
```

## 使用自己的字体

公式默认使用 New Computer Modern Math。用 `formula.NewRenderer` 可以创建使用其他 OpenType 字体的渲染器：

```go
renderer, err := formula.NewRenderer(formula.Fonts{Math: mathFont, Text: textFont})
if err != nil {
	return err
}

formula.View{Source: "x^2", Renderer: renderer}
ui.TextView{Markdown: source, Plugins: []textview.Plugin{renderer.Plugin()}}
```

- `Math` 必须带有 OpenType 的 `MATH` 表。`Text` 用于 `\text` 和 `\operatorname`。
- `Fallbacks` 补上其他字体缺少的字符；文本里仍缺少的字符使用系统字体。
- 只创建一个渲染器并共用它。解析一个大字体约需十分之一秒，应放在引擎的 goroutine 之外。
- 请确认字体的许可证允许随应用分发。

## 复制公式

选中并复制公式时，剪贴板会得到三种形式。用 `formula.Copy` 可以在自己的按钮里复制：

```go
ui.Button{Text: "Copy", OnPress: func() { formula.Copy(cx, source, formula.TeX, true) }}
```

| 类型 | 内容 |
| --- | --- |
| `text/plain` | 源码；从文本视图复制时用 `$` 或 `$$` 包住 |
| `application/mathml+xml` | Presentation MathML |
| `text/x-tex` 或 `text/x-typst` | 源码 |

平台只能写纯文本时，复制得到源码。`formula.MathML` 和 `formula.ClipboardItem` 不经过剪贴板，直接返回同样的内容。

## 处理错误

- 无法解析的部分用 `ErrorStyle` 的颜色标出，其余部分照常绘制。
- 公式过大无法排版，或字体加载失败时，按 `ErrorClass` 和 `ErrorStyle` 显示源码。
- 源码还在接收时，可以先[隐藏错误](streaming.md#公式)，直到接收结束。

## 设置辅助技术读出的内容

公式按含义读出，支持英文和中文，例如 `E = mc^2` 的英文读法是 “E equals m c squared”。设置 `Label` 可以换成别的内容：

```go
formula.View{Source: "E = mc^2", Label: "Mass–energy equivalence"}
```

## 响应指针

`OnHit` 告诉编辑器指针下是源码的哪一部分，以及最近的光标位置：

```go
formula.View{Source: source, OnHit: func(e formula.HitEvent) {
	if e.Phase == formula.HitClick && e.Found {
		selectSource(e.Hit.Source.Start, e.Hit.Source.End)
	}
}}
```

把编辑器发现的问题交给 `Diagnostics`，事件就会带上指针下的那些问题。
