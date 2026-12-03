// Package tsx gives TSX the module nsgo-diagram, whose Diagram is the diagram package's View, which links limu: an app whose TSX uses it imports this package for its effect. TextView takes plugins={[{ codeLanguage: "mermaid", renderCode: (code) => <Diagram source={code.code} /> }]}.
package tsx

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/tsx"

	diagram "github.com/nsgo-dev/nsgo-diagram"
)

// Module is the TSX module Diagram is imported from.
const Module = "nsgo-diagram"

func init() {
	tsx.Register(Module, map[string]core.Node{"Diagram": diagram.View{}}, tsx.TypePrefix("Diagram"))
	// An app can override only the theme fields it needs, as in Go.
	tsx.Optional[diagram.Theme]("Background", "Text", "Muted", "Line", "Surface", "SurfaceAlt", "Border", "Accent", "Critical", "Series", "Radius", "StrokeWidth")
}
