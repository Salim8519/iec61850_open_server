# 0253 Terminal page: Tools › Terminal

Date: 2026-12-15. Owner: "Bro do the ui tool too" and "Do all". Phase 4 of
[testing/terminal-plan.md](../../testing/terminal-plan.md), design accepted earlier the same day,
decision [ADR-0154](../../decisions/ADR-0154-terminal-tool.md). Layers: page (new
`features/tools/terminal/`, `api/terminal*.ts`, `copy/terminal.ts`, Tools card, sidebar rule,
Ctrl+S rule, Vite proxy), Go engine (STATE `seq`, output before state, protocol list), docs.

## Change

- **Tool**: a Terminal card in Tools, shown only when `GET /api/v1/terminal/tabs` is served (the
  Python engine answers 404). The app sidebar shows icons only while the tool is open
  (`data-compact-nav` reuses the narrow layout rule).
- **Layout** (`docs/design/layout.md`): 300 px sessions column with the tool header, New session,
  New folder, fold to a 52 px strip, filter, "Saved in the project …", folders and rows (protocol
  badge, name, monospace address, ⋯ Connect/Edit/Duplicate/Delete); tabs directly on the terminal;
  one status bar under it (state in words and symbol, address, reason, Disconnect/Reconnect, View
  only, Break, Find, Copy all, theme, Full view). Nothing above the terminal.
- **Screen**: xterm.js 6.0.0 with the fit, WebGL (DOM renderer if WebGL is lost) and search addons,
  as a lazy chunk (126 KB compressed) loaded when the tool opens; dark high-contrast theme by default
  (`#0B0F14`, every text colour at least 10:1), light theme (6.5:1), forced colours followed; the
  page zoom is cancelled on the screen so selection and mouse positions are exact.
- **Keys and paste**: a focused terminal owns its keys (Ctrl+S goes to the device, not Save);
  Ctrl+Shift+C/V/F copy, paste and find; every paste passes a check and text with a line break or
  control characters asks first, naming the session; right-click opens a menu and never pastes.
- **Socket client** (`api/terminalSocket.ts`): numbered input per connection kept until
  acknowledged and resent after a dropped socket; output drawn once and reported drawn (FLOW) after
  xterm wrote it; reconnects with growing waits; "opened elsewhere" waits for *Show here*, which
  drops unacknowledged keys rather than sending them late.
- **Engine fixes found by the page**: (1) a reloaded page restarted its numbers at 1 and the engine
  took its first keys for resends of the earlier page's keys and dropped them; STATE now carries
  `seq` (last number taken or refused) and the page continues after it. (2) A state change could
  overtake held-back output ("Closed by the device" printed before the device's last words); the
  sender now flushes output before a STATE frame. `GET /terminal/tabs` lists the `protocols` built.
- **Dependencies**: `@xterm/xterm` 6.0.0, `@xterm/addon-fit` 0.11.0, `@xterm/addon-webgl` 0.19.0,
  `@xterm/addon-search` 0.16.0 (MIT), pinned exactly; Vite proxy `ws: true`.

## Evidence

- Node tests `studio/tests/frontend/terminal*.test.ts` (20 tests: place, layout, identity,
  themes, input, paste, parity, socket client) pass; the whole frontend suite passes; `tsc` and
  `vite build` pass.
- Go: `TestANewPageContinuesAfterTheLastSeq`, `TestTheDevicesLastWordsComeBeforeItsEnd` (fails on
  the previous send order, passes now); terminal and terminalapi suites pass with `-race`.
- Chromium (Playwright) against the composed Go engine on Linux with a TCP test console: new
  session saved and connected, commands typed and answered, page reload resumed with the full
  history, the device closed and Enter reconnected, view only refused keys in words, a two-line
  paste asked first and then sent; light theme, folded list and full view screenshots reviewed.

## Limitations

- Not run on Windows or in the packaged window yet. The 1366 x 768 and 1920 x 1080 checks, Ctrl+S
  on the wire, and reload during fast output are still to do (plan phase 4). The exit prompt cannot
  list open sessions (TERM-27 not built).
