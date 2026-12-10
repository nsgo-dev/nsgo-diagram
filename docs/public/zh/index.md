---
title: 简介
description: NSGo Rich 能画什么、怎样用在 NSGo 应用里，以及从哪里开始。
order: 1
---

NSGo Rich 在 [NSGo](https://nsgo.dev/zh/) 应用里绘制数学公式和 Mermaid 图表。把它的插件传给文本视图，Markdown 里的公式和 `mermaid` 代码块就会画出来：

```go
textview.TextView{Markdown: source, Plugins: rich.Plugins()}
```

两者都画在 NSGo 自己的画布上，不用网页视图，也不用 JavaScript。

## 能画什么

- **[公式](formulas.md)**：用 TeX 或 Typst 书写，字号和颜色跟随周围的文本。辅助技术能读出公式，复制时得到 TeX 和 MathML。
- **[图表](diagrams.md)**：支持 [Pele](https://github.com/obsidianmd/pele)（Obsidian 团队的 Mermaid 渲染器）能画的所有类型。图表适应容器宽度，跟随浅色和深色，能打开链接。

## 选择要导入的包

`formula` 与 `diagram` 互不导入，应用只链接实际导入的渲染器。

| 导入 | 得到 | 链接 |
| --- | --- | --- |
| `github.com/nsgo-dev/nsgo-rich` | 两种插件 | 两个渲染器 |
| `github.com/nsgo-dev/nsgo-rich/formula` | 公式 | [Untie](https://github.com/caelyreth/untie) 和 1.4 MB 的数学字体 |
| `github.com/nsgo-dev/nsgo-rich/diagram` | 图表 | [limu](https://github.com/firede/limu) |

每个包旁边都有一个供 [TSX 应用](tsx.md)使用的 `tsx` 包。

## 从哪里开始

1. [快速开始](getting-started.md)：添加模块，做一个画出公式和图表的小应用。
2. [文本视图](text-views.md)：把插件交给一个或所有文本视图。
3. [公式](formulas.md)和[图表](diagrams.md)：在文本视图之外显示它们，更换字体、颜色和图标。
4. [流式回复](streaming.md)：边接收边显示聊天回复。
5. [TSX](tsx.md)：在 TSX 里使用两者。
6. [平台](platforms.md)：各平台上的运行方式。

所有类型和字段见 [Go 参考文档](https://pkg.go.dev/github.com/nsgo-dev/nsgo-rich)。
