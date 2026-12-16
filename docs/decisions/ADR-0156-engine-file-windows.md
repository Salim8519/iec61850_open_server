# ADR-0156: The engine shows the Windows Open and Save windows; files can be dropped on the window

Accepted: 2026-12-16. Owner, 2026-12-16: "Restricted laptops, why the open button doesn't open
to browse cids or project? In my laptop fine but company laptops no", then (after the
explanation) "even the Windows browsing window doesn't appear … only on the company laptop",
"how can we avoid this problem?", "agreed, do the work". Change
[0258](../changes/2026/0258-engine-file-windows.md). Amends the file actions of
[interactions.md](../design/interactions.md) and ADR-0135 (Save as…).

## Problem

ScadaBench's window is Edge or Chrome in app mode. Open, every import button and Save as… asked
the browser for its file window (`<input type="file">`, `showSaveFilePicker`). Company laptops
commonly set the browser policy **AllowFileSelectionDialogs = false** (Group Policy or Intune),
which applies to every browser window on the PC, the app's own profile included. The browser then
ignores the request: no window, no message. The same build works on a personal laptop.

## Decision

1. **The Go engine shows the standard Windows windows itself** (`internal/filedialog`):
   `GetOpenFileNameW` and `GetSaveFileNameW` (comdlg32, already part of Windows) on a fresh
   locked OS thread with a single-threaded COM apartment, per-monitor DPI awareness, the Common
   Controls 6 look (shell32's manifest, activated for that thread only) and an invisible,
   always-on-top owner at the middle of the foreground window, so the window opens above
   ScadaBench. Browser policies do not reach it. One window at a time; the thread ends with it.
2. **Routes** (`api/filesapi`, Go-only, behind the usual 403/401/402 order):
   - `GET /api/v1/files` → `{"dialogs": bool, "data_folder": path}`;
   - `POST /api/v1/files/open` `{"title", "accept", "multiple"}` → the picked files as
     `multipart/form-data` (a JSON `names` field, then one `file` part each, so any name
     survives), `204` when cancelled, words for a busy window, a refused read or more than 1 GB;
   - `POST /api/v1/files/save-project` `{"name"}` → the engine writes the same bytes as
     `GET /project/download` to a temporary file beside the chosen name, flushes and renames it
     in; `{"saved": false}` when cancelled. It saves a copy, as before.
3. **One chooser for every Browse button** (`ui/chooseFile.ts`): it opens the engine's window
   when `GET /files` said so (read at the click, so the browser's chooser keeps its click when
   the answer is not in yet), else the browser's. The picked files are put into the same hidden
   input and its `change` fires, so opening, importing and every tool's reading code are
   unchanged. Inputs inside a label button use `labelChoose`. Problems reach the error banner.
   While the window is open a note at the top says where to look (it blocks nothing).
4. **Save as…** uses the engine's Save window first, then the browser's, then a download.
5. **Drop to open**: a CID, ICD, SCD, IID or `.scadabench` file dragged from Explorer onto the
   window opens like File › Open (`app/useFileDrop.ts`); one file at a time; refused in words
   while IEDs run, the app is busy or a window is open; a dropped file never makes the window
   leave ScadaBench. Needs no file window at all.

## Compatibility

Additive. The frozen Python engine answers `GET /files` 404 and the page keeps the browser's
chooser, so development on Python behaves as before; the Go engine (released and development
default) behaves the same in both. Non-Windows engines answer `dialogs: false`. The licence gate
answers 402 before a licence exists, so the licence screen keeps the browser's chooser and its
paste box. No new dependency (`golang.org/x/sys/windows` already used).
