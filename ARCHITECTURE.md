# NSGo Rich architecture

NSGo Rich is one Go module of heavy rich-content plugins for [NSGo](https://github.com/nsgo-dev/nsgo): a TeX and Typst formula renderer built on Untie and an embedded math font, and a Mermaid diagram renderer built on limu. Each renderer is its own package, so an app links only the engines it imports.

## Code map

| Package | Responsibility |
| --- | --- |
| `formula` | Formula layout, drawing, speech, clipboard and the `textview` plugin; embeds the math font from `formula/fonts` |
| `diagram` | Mermaid parsing, layout, painting, hit testing, tooltips and the `textview` plugin |
| `formula/tsx`, `diagram/tsx` | Register `Formula` and `Diagram` into the TSX module `"nsgo-rich"` |
| `rich` (root) | `Plugins()`, which opts into both renderers |
| `tsx` (root) | Blank-imports both TSX packages |
| `examples/` | Runnable showcase apps, not part of the API |

## Boundaries

- `formula` and `diagram` never import each other, directly or through a shared helper package.
- An app importing only `diagram` must not link Untie or the math font; one importing only `formula` must not link limu.
- Only the root `rich` and `tsx` packages may import both renderers, because importing them is the opt-in to linking both.
- `diagram` reads no `ui` colors; apps theme it through `ThemeFunc`, so the renderer stays independent of the `ui` palette.
- Both TSX packages register into the same module name, and `go tool nsgo check` generates `.nsgo/types/nsgo-rich.d.ts` from what the host actually registered.

## Core flows

On native targets the formula font is parsed off the main thread. On the web, formula layout runs in a dedicated Web Worker that reuses the page's compiled Wasm module, falling back to the page when the browser has no `Worker`, because parsing the font and laying out formulas would otherwise block the page. HarmonyOS and WeChat mini programs run everything in the app's own Wasm instance.

## Verification

CI in `.github/workflows/test.yml` runs headless checks and tests, native macOS tests, Chrome tests and a vet of every target. Check visual changes against the screenshots it uploads; the commands are in the [README](README.md#development).
