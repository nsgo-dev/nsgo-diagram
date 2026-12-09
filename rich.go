// Package rich bundles NSGo's rich-content textview plugins (math formulas and Mermaid diagrams) for apps that want both. Apps that need only one can import github.com/nsgo-dev/nsgo-rich/formula or github.com/nsgo-dev/nsgo-rich/diagram directly to avoid linking the other renderer.
package rich

import (
	"github.com/nsgo-dev/nsgo/base/textview"

	"github.com/nsgo-dev/nsgo-rich/diagram"
	"github.com/nsgo-dev/nsgo-rich/formula"
)

// Plugins returns textview plugins for both math formulas and Mermaid diagrams, for textview.TextView{Plugins: rich.Plugins()} or textview.Provide(cx, rich.Plugins()...).
func Plugins() []textview.Plugin {
	return []textview.Plugin{
		formula.Plugin(),
		diagram.Plugin(),
	}
}
