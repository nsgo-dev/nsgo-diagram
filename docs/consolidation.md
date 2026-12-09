# Consolidation Plan: nsgo-diagram + nsgo-formula → nsgo-rich

## Goal

Merge `nsgo-dev/nsgo-formula` into `nsgo-dev/nsgo-diagram` and rename the repository to `nsgo-dev/nsgo-rich`, giving NSGo apps a single repository and Go module for rich-content plugins (math formulas and Mermaid diagrams) without sacrificing per-feature binary size isolation.

## Target Users

- Go developers building NSGo apps with `base/textview`, `ui.TextView`, or standalone `formula.View` / `diagram.View`
- TSX developers using `nsgo-tsx` who import `Formula` and/or `Diagram` from `"nsgo-rich"`

## Scope (v1)

- Rename repository and Go module to `github.com/nsgo-dev/nsgo-rich`
- Move existing Mermaid diagram code into `diagram/` (`diagram/locales`, `diagram/tsx`)
- Import `nsgo-formula` into `formula/` (`formula/fonts`, `formula/locales`, `formula/tsx`)
- Add root convenience package `rich` (`rich.Plugins()`) and root `tsx` package
- Register both TSX components under the unified TSX module `"nsgo-rich"`
- Merge `NOTICE` attributions, `examples/`, CI workflows, and bilingual `README` docs

## Out of Scope

- Adding new renderers (e.g. charts, music notation, syntax highlighting) in this migration
- Changing the public rendering behavior or visual styling of `formula.View` or `diagram.View`
- Updating external repositories (`nsgo-dev/nsgo`, `nsgo-dev/nsgo-tsx`) inside this repository's PRs — those will be tracked as follow-up changes after `nsgo-rich` is ready
- Archiving `nsgo-dev/nsgo-formula` before the merge is verified and complete
