# NSGo Rich

Native formula and Mermaid diagram plugins for NSGo apps. Read [ARCHITECTURE.md](ARCHITECTURE.md) before coding.

## Principles

- Keep the link isolation in [ARCHITECTURE.md](ARCHITECTURE.md#boundaries); a change that makes one renderer pull in the other's engine is a regression.
- Keep public rendering behavior and visual styling unchanged unless the user asks.

## Working with the user

- Ask before breaking public API, changing dependencies or publishing a release.
- Changes to `nsgo-dev/nsgo` or `nsgo-dev/nsgo-tsx` belong in those repositories, not here.

## Verification

Run the commands in the [README](README.md#development) and keep them passing; add tests for new behavior and fixed bugs.

## Documentation

- Update a document only when a fact its reader needs changes.
- Avoid secondary labels and descriptions that restate a heading or value; let the layout explain.
- Write only what code and comments cannot show: purpose, boundaries and reasons, not names, fields, defaults or step-by-step behavior.
- Keep each document within its budget; check its size after editing it and trim it before handing off when it is over.
- Record completed user-visible outcomes as one-clause bullets crediting each pull request's author, such as `(#12 by @alice)`, in a kebab-case fragment under `changelog.d/`, never directly in `CHANGELOG.md`.
- At release time, fold `changelog.d/` into `CHANGELOG.md`; remove the published section once its GitHub Release is live.
- Do not write or maintain roadmap files in the repository; track planned work and gaps in GitHub Issues.
- Repair documents you touch instead of only appending to them.
- `docs/public/` holds the guides nsgo.dev reads; keep `en/` and `zh/` equivalent, page for page, with the same `order`.
- Keep `README.md` and `docs/readme/README.zh-CN.md` equivalent; everything else, including code comments, is English.
- Keep documentation on the code branch and reconcile it during merges.
