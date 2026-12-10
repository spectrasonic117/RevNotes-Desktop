# RevNotes Wails migration
Branch `feat/wails-migration`; local work-unit commits. Checks: Go, Bun, and the native macOS app with temporary note data.

## Specs

- S1: “usa por defecto electron, pero quiero reescribirlo para Wails v3, tambien pasar el codigo de javascript a typescript”
- S2: “debe salir un archivo compilado de macos apple silicon”
- S3: “ve probando el ejecutable .app tambien necesito que funcione todo exactamente igual”
- S4: “puedes usar bun para instalar ejecutar todo”

## Tasks

- T1 (S1, S3) — Port the note storage and test Electron data compatibility; inline; self-check passed; commit `08b4b9b`; independent check unavailable (rate limit). Risk: item 1 (existing note data).
- T2 (S1, S3, S4) — Move the editor and desktop bridge to TypeScript/Wails and prove functional parity; inline; build and tests passed, full parity not proven; commit `46b01df`. Risk: item 2 (HTML loaded from disk in the bound webview).
- T3 (S2, S3, S4) — Package, launch and exercise the macOS Apple Silicon app; inline; signed arm64 build and launch verified; commit `46b01df`. Risk: item 5 (macOS build and signing).

## Log

L1:

> Necesito que re escribas este proyecto, usa por defecto electron, pero quiero reescribirlo para Wails v3, tambien pasar el codigo de javascript a typescript, debe salir un archivo compilado de macos apple silicon
>
> ve probando el ejecutable .app tambien necesito que funcione todo exactamente igual, puedes usar bun para instalar ejecutar todo

L2: Baseline 9a6f8b0: Electron reads HTML (or plain text) in UTF-8 `.txt` files at `~/Documents/RevNotes/RevNotes-Folders/<folder>`. Keep that location and representation in place; exercise both with disposable data. Quill baseline is 1.3.6 with the Snow theme. The read-only explorer was rate-limited; the parent inspected the three JavaScript entry points directly.

L3: Go package and Bun autosave tests were observed failing before implementation and passing afterward. A TypeScript failure in ambient Bun/Vite declarations was resolved by scoping browser type checking to the browser. `bun install --frozen-lockfile`, `bun run build`, `bun test` and `go test ./...` pass. `codesign --verify --strict` passes; executable is native `arm64`, with minimum deployment target 12.0. The compiled app opened a legacy-format note (heading, bold, list, emoji), created a note and reflected an autosaved title on disk using an isolated fixture. The legacy Electron app was not captured live: the isolated package install hit an integrity error and the subsequent binary opened no visible window. The independent verifier did not execute (rate limit).

L4: The final `.app` reopened against the same fixture and created and removed a test folder through the native window. The renaming persisted across restart. External video playback and actual window elevation were not verified. The native review of `08b4b9b` was declined. Local slices: `08b4b9b` (store), `46b01df` (desktop and local bundle). The desktop slice exceeds the usual review workload because it also removes the old Electron implementation and its two lockfiles; no publishing was performed.

L5: Native review of the desktop slice stopped at `lens_context_budget_exceeded`; the provider created no review authority and requires smaller candidates before another review. The compiled artifact and functional observations are unaffected. The slice remains unreviewed.
