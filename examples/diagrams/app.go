// Command diagrams shows Mermaid diagrams in an NSGo app: a document whose diagrams follow ui's palette, and a chat reply that streams one in, which shows as code until its block is complete.
package main

import (
	"time"

	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/base/textview"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

const document = "# Diagrams\n\nA write reaches the screen in one commit:\n\n" +
	"```mermaid\nflowchart LR\n  W[Signal write] --> C{Commit}\n  C -->|main thread| V[Native views]\n  C -->|web| D[DOM]\n```\n\n" +
	"The app asks, and the platform answers:\n\n" +
	"```mermaid\nsequenceDiagram\n  App->>Platform: Measure text\n  Platform-->>App: Width\n  App->>Platform: Draw\n```\n\n" +
	"Where a frame's time goes:\n\n" +
	"```mermaid\npie\n  \"Layout\" : 4\n  \"Drawing\" : 7\n  \"Commit\" : 2\n```\n"

const reply = "Here is how a request flows:\n\n" +
	"```mermaid\nflowchart TD\n  Q[Question] --> M[Model]\n  M --> A[Answer]\n  A -->|streams| U[Chat]\n```\n\n" +
	"The diagram draws once its block is complete."

// Root is the app's screen.
func Root(cx *core.Scope) core.Node {
	warm := false
	cx.SetTheme(core.DefaultTheme())
	return core.Scroll{Style: core.Style{FlexGrow: 1}, Children: []core.Node{
		core.View{Style: core.Style{Padding: core.All(24), PaddingEnv: core.EnvAll(core.EnvSafeArea), Gap: 16}, Children: []core.Node{
			ui.Button{Text: "Change palette", TestID: "palette", Variant: ui.ButtonSecondary, OnPress: func() {
				warm = !warm
				if warm {
					cx.SetTheme(warmTheme())
				} else {
					cx.SetTheme(core.DefaultTheme())
				}
			}},
			ui.TextView{TestID: "document", Markdown: document, Selectable: true, Plugins: []textview.Plugin{themedDiagram}},
			chat(cx),
		}},
	}}
}

// chat streams a reply with a diagram in it, a few characters at a time, as an AI chat does.
func chat(cx *core.Scope) core.Node {
	streamed := core.NewSignal(cx, "")
	streaming := core.NewSignal(cx, false)
	var step func()
	step = func() {
		sent := streamed.GetUntracked()
		if len(sent) >= len(reply) {
			streaming.Set(false)
			return
		}
		streamed.Set(reply[:min(len(reply), len(sent)+6)])
		cx.AfterFunc(30*time.Millisecond, step)
	}
	return core.View{Style: core.Style{Gap: 12}, Children: []core.Node{
		ui.Button{Text: "Stream a reply", TestID: "stream", Disabled: streaming.Get, OnPress: func() {
			streamed.Set("")
			streaming.Set(true)
			step()
		}},
		core.Show{When: streaming.Get,
			Then: func(cx *core.Scope) core.Node {
				colors := ui.ColorsOf(cx)
				caret := core.Text{Content: "▍", StyleFunc: func() core.Style { return core.Style{Color: colors.Accent()} }}
				return ui.TextView{TestID: "reply", MarkdownFunc: streamed.Get, Options: textview.Options{Streaming: true}, StreamingCaret: caret,
					Plugins: []textview.Plugin{themedDiagram}}
			},
			Else: func(cx *core.Scope) core.Node {
				return ui.TextView{TestID: "reply", MarkdownFunc: streamed.Get, Selectable: true, Plugins: []textview.Plugin{themedDiagram}}
			}},
	}}
}

func main() { nsgo.Run(Root) }
