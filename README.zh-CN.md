# NSGo Diagram

[English](README.md) | 简体中文

为 [NSGo](https://github.com/nsgo-dev/nsgo) 应用原生绘制 Mermaid 图表。[limu](https://github.com/firede/limu) 解析并排版 Pele 支持的所有图表类型——流程图、时序图、类图、状态图、实体关系图、甘特图、饼图、思维导图、时间线等，本模块用平台字体把它们画在画布上，随应用切换浅色或深色。按下带链接的元素会打开链接，指针停在元素上时显示提示，容器较窄时宽流程图会改为纵向排列。

## 安装

```sh
go get github.com/nsgo-dev/nsgo-diagram
```

## 在 TextView 中绘制 mermaid 代码块

把插件交给文本视图，其中的 `mermaid` 代码块就会画成图表：

```go
import (
	"github.com/nsgo-dev/nsgo/base/textview"

	diagram "github.com/nsgo-dev/nsgo-diagram"
)

textview.TextView{Markdown: source, Plugins: []textview.Plugin{diagram.Plugin()}}
```

`ui.TextView` 也有同样的 `Plugins` 字段，`textview.Provide` 可以把插件提供给某个作用域下的所有文本视图。仍在流式输出的代码块在完整之前显示为代码，复制时得到带围栏的源码，解析失败的图表显示其源码。

在其他地方用 `diagram.View` 显示图表，它按容器宽度排版。`Icons` 把 `"fa:fa-car"` 这样的 Mermaid 名称映射到 `*core.SVG` 文档，`Label` 覆盖辅助技术读出的内容。

## 跟随 ui 调色板

图表包本身不读取 `ui` 的颜色。要用你的调色板绘制图表，就在自己的插件里返回带 `ThemeFunc` 的 `diagram.View`。画布绘制时才读取这个函数，所以调色板或外观变化时图表会就地换色；留空（零值）的颜色保持默认。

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

在 Go 宿主中以副作用方式导入 `tsx` 包，与 NSGo 的 `tsx/textview` 或 `tsx/ui` 并列。它把 `Diagram` 注册到 TSX 模块 `nsgo-diagram`，`go tool nsgo check` 会把类型写入 `.nsgo/types/nsgo-diagram.d.ts`。

```go
import _ "github.com/nsgo-dev/nsgo-diagram/tsx"
```

```tsx
import { TextView } from "nsgo/base";
import { Diagram } from "nsgo-diagram";

<TextView markdown={source}
  plugins={[{ codeLanguage: "mermaid", renderCode: (code) => <Diagram source={code.code} errorClass="font-mono" /> }]} />
```

`Diagram` 接受 `source`、`fontSize`、部分 `theme`（`DiagramTheme`）、`icons`、`accessibilityLabel` 和常用的样式属性。沙箱中的代码包只有在其 `tsx.Sandbox` 的 `Modules` 列出 `"nsgo-diagram"` 时才能导入它。

## 示例

[`examples/diagrams`](examples/diagrams) 展示一份图表跟随调色板的文档，以及一条流式输出图表的聊天回复：

```sh
go tool nsgo dev examples/diagrams
```

## 开发

```sh
go tool nsgo check
go tool nsgo test
```

## 许可

Apache License 2.0；见 [LICENSE](LICENSE) 和 [NOTICE](NOTICE)，后者注明了 limu（MIT）。
