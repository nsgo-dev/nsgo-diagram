---
title: Platforms
description: Where formulas and diagrams run, and what differs on each platform.
group: Reference
order: 30
---

Formulas and diagrams work on every platform below with the same code.

| Platform | How they run | Checked by CI |
| --- | --- | --- |
| macOS, Windows, Linux | In the app | Tests on macOS |
| iOS, iPadOS, Android | In the app | Vetted |
| watchOS | In the app | Vetted |
| Web | Diagrams in the page, formulas in a Web Worker | Tests in Chrome |
| HarmonyOS, WeChat mini programs | In the app's WebAssembly instance | Vetted |

"Vetted" means the code is checked for that platform but its tests do not run there.

## While the font loads

The math font loads in the background when the first formula shows. Until then, a formula is an empty square the size of one character. Diagrams use the platform's font and need no loading.

## On the web

Formulas are laid out in a Web Worker, so a page stays responsive while the font loads.

- The nsgo tool writes `nsgo-worker.js` next to the app. Publish it with the other files.
- The worker reuses the WebAssembly the page has compiled, and downloads nothing again.
- A page that loads the app from another origin starts the worker from a `Blob`. Its content security policy must allow `blob:` in `worker-src`.
- Where no worker can start, formulas are laid out in the page.

## What differs

| Feature | Where |
| --- | --- |
| A diagram's tooltips | Desktops, when the pointer rests on an item |
| Copying a formula as MathML and TeX source | Where the platform writes more than plain text; elsewhere the copy is the source |
