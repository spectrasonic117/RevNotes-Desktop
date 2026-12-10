# RevNotes Wails migration
Branch `feat/wails-migration`; local work-unit commits. Checks: Go, Bun, and the native macOS app with temporary note data.

## Specs

- S1: “usa por defecto electron, pero quiero reescribirlo para Wails v3, tambien pasar el codigo de javascript a typescript”
- S2: “debe salir un archivo compilado de macos apple silicon”
- S3: “ve probando el ejecutable .app tambien necesito que funcione todo exactamente igual”
- S4: “puedes usar bun para instalar ejecutar todo”

## Tasks

- T1 (S1, S3) — Port the note storage and test Electron data compatibility; inline; in progress; commit pending. Risk: item 1 (existing note data).
- T2 (S1, S3, S4) — Move the editor and desktop bridge to TypeScript/Wails and prove functional parity; inline; pending; commit pending. Risk: item 2 (HTML loaded from disk in the bound webview).
- T3 (S2, S3, S4) — Package, launch and exercise the macOS Apple Silicon app; inline; pending; commit pending. Risk: item 5 (macOS build and signing).

## Log

L1:

> Necesito que re escribas este proyecto, usa por defecto electron, pero quiero reescribirlo para Wails v3, tambien pasar el codigo de javascript a typescript, debe salir un archivo compilado de macos apple silicon
>
> ve probando el ejecutable .app tambien necesito que funcione todo exactamente igual, puedes usar bun para instalar ejecutar todo

L2: Baseline 9a6f8b0: Electron reads HTML (or plain text) in UTF-8 `.txt` files at `~/Documents/RevNotes/RevNotes-Folders/<folder>`. Keep that location and representation in place; exercise both with disposable data. Quill baseline is 1.3.6 with the Snow theme. The read-only explorer was rate-limited; the parent inspected the three JavaScript entry points directly.
