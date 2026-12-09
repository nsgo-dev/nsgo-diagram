// Package tsx registers both Formula and Diagram into the TSX module "nsgo-rich", which links both Untie (with its bundled math font) and limu. Apps whose TSX uses only one can import github.com/nsgo-dev/nsgo-rich/formula/tsx or github.com/nsgo-dev/nsgo-rich/diagram/tsx directly to avoid linking the other renderer.
package tsx

import (
	_ "github.com/nsgo-dev/nsgo-rich/diagram/tsx"
	_ "github.com/nsgo-dev/nsgo-rich/formula/tsx"
)

// Module is the TSX module Formula and Diagram are imported from.
const Module = "nsgo-rich"
