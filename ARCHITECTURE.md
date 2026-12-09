# NSGo Rich Architecture

NSGo Rich (`github.com/nsgo-dev/nsgo-rich`) consolidates heavy rich-content rendering plugins for [NSGo](https://github.com/nsgo-dev/nsgo) into a single Go module while keeping each renderer isolated so apps only link what they import.

## Tech Stack

- **Language & Toolchain**: Go (1.27+), built and checked with `go tool nsgo`
- **UI Engine**: `github.com/nsgo-dev/nsgo` (`core`, `base/textview`, `tsx`)
- **Formula Engine**: `github.com/caelyreth/untie` + embedded `NewCMMath-Book.otf` (1.4 MB, GUST Font License)
- **Diagram Engine**: `github.com/firede/limu` (Mermaid layout & scene model)
- **License**: Apache License 2.0 (with third-party notices in `NOTICE`)

## Module & Package Layout

```text
github.com/nsgo-dev/nsgo-rich
├── rich.go              # Convenience root package: Plugins() returning formula + diagram plugins
├── tsx/                 # Convenience TSX registration importing both formula/tsx and diagram/tsx
├── formula/             # Standalone TeX & Typst math renderer (no dependency on diagram/limu)
│   ├── fonts/           # Embedded New Computer Modern Math font + license
│   ├── locales/         # Speech & UI localization for formulas
│   └── tsx/             # Registers Formula into TSX module "nsgo-rich"
├── diagram/             # Standalone Mermaid diagram renderer (no dependency on formula/untie/fonts)
│   ├── locales/         # UI localization for diagrams
│   └── tsx/             # Registers Diagram into TSX module "nsgo-rich"
└── examples/
    ├── formulas/        # Formula showcase & streaming chat example
    └── diagrams/        # Diagram showcase & streaming chat example
```

## Link Isolation Rules

1. `formula` and `diagram` MUST NOT import each other.
2. Apps that import only `github.com/nsgo-dev/nsgo-rich/diagram` MUST NOT link `untie` or the embedded math font.
3. Apps that import only `github.com/nsgo-dev/nsgo-rich/formula` MUST NOT link `limu`.
4. Importing the root package (`github.com/nsgo-dev/nsgo-rich`) or root `tsx` package opts into both.

## TSX Registration

`nsgo/tsx.Register` appends exports into the target module name. Both `formula/tsx` and `diagram/tsx` register into `"nsgo-rich"`:

- `formula/tsx` exports `Formula` (`FormulaDialect`, etc.)
- `diagram/tsx` exports `Diagram` (`DiagramTheme`, etc.)
- `tsx` blank-imports both for apps that want everything in one line

`go tool nsgo check` generates `.nsgo/types/nsgo-rich.d.ts` containing only the components registered by the Go host.

## Platforms & Verification

- **Desktop & Mobile (macOS, Windows, Linux, iOS, Android, watchOS)**: Native canvas rendering; formula font parsed off the main thread.
- **Web**: Formula layout runs in a dedicated Web Worker (`nsgo-worker.js`) reusing the compiled Wasm module (with in-page fallback).
- **Mini-programs / HarmonyOS**: In-instance Wasm execution.
- **CI**: Headless check & test, macOS native test, Chrome web test, and `go tool nsgo check -target all`.
