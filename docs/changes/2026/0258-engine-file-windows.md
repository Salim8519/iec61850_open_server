# 0258 Open and Save as… work on locked-down company laptops; drop files to open

Date: 2026-12-16. Owner: "Restricted laptops, why the open button doesn't open to browse cids or
project? In my laptop fine but company laptops no", "even the Windows browsing window doesn't
appear", "how can we avoid this problem?", "agreed, do the work". Decision
[ADR-0156](../../decisions/ADR-0156-engine-file-windows.md). Layer: Go engine (new package and
routes), page, docs.

## Cause

Open, every import button and Save as… used the browser's file window. Company laptops often set
the Edge/Chrome policy `AllowFileSelectionDialogs` to false; the browser then ignores the click
without a window or a message. It applies to the app window too, because it is Edge or Chrome.

## Change

- **Go** `internal/filedialog`: the Windows Open and Save windows (`GetOpenFileNameW`,
  `GetSaveFileNameW`) from the engine, on their own locked thread (COM apartment, sharp text,
  current Windows look, always on top over ScadaBench); one at a time; NUL-separated multi-pick
  read; extensions taken from the input's `accept`, MIME types left out; Windows-safe names.
- **Go** `api/filesapi`: `GET /api/v1/files` (can show the windows, data folder),
  `POST /files/open` (picked files as multipart, 204 on cancel, words for busy, folder, unread
  or too large), `POST /files/save-project` (writes the project copy through a temporary file
  and a rename). Mounted with the project routes; listed Go-only in the route inventory test.
- **Page**: `ui/chooseFile.ts` opens the engine's window when offered, else the browser's, and
  feeds the picked files to the input's own `onChange`; used by File › Open, Devices and SLD
  import, gateway CSV and Excel, SCADA master CSV, SNMP device CSV/walk and MIB import (several
  files), IED re-import, the CSV trace and the licence file. `api/files.ts` (raw fetch, Python 404
  keeps the browser chooser); `apiResponse` in `api/client.ts` for a file answer with the usual
  errors; Save as… tries the engine first. A note at the top while the Windows window is open.
- **Drop to open** (`app/useFileDrop.ts`, `app/FileNotes.tsx`): drag a CID/ICD/SCD/IID or
  `.scadabench` file onto the window; a card says what a drop does or why not now (IEDs running,
  busy, a window open); a wrong file or several files are refused in words.
- `projectFileName` moved to `state/projectFile.ts` (pure, testable) with the new `opensFile`.

## Evidence

- Go: `filedialog` tests (patterns, filter text, UTF-16, multi-pick split, names, one window at a
  time); `filesapi` tests (places, open in order with an Arabic and a quoted name, cancel, busy,
  too many, window error, missing file, folder, bad JSON, save written over an old copy without
  leftovers, cancel, refused folder); route inventory; `GOOS=windows go vet` and build of every
  package; the Windows struct sizes checked against C (OPENFILENAMEW 152/88, ACTCTXW 56/32 bytes).
- Node: `fileWindows.test.ts` (drop filter, every file input uses the shared chooser, Python
  fallback, Save as order, drop never navigates, Settings row); suite 573 pass; `tsc`; `vite build`.
- Chromium against the composed Go engine (Linux): `GET /files` answers `dialogs:false` and the
  folder, `POST /files/open` refuses in words; a dropped SCD opens Choose IEDs; a `.txt` is
  refused; with the Windows answers simulated, File › Open shows the note, then Choose IEDs with
  the Arabic file name, a cancel does nothing, a busy window shows its words, Save as… reports
  "Project saved as a file."

## Limitations

- **Not yet run on Windows**: the windows themselves (look, position above ScadaBench, focus)
  are compiled and size-checked but must be tried on the owner's laptop and a company laptop. If
  Windows refuses the focus, the window is still on top and takes focus on the first click.
- The licence screen before activation keeps the browser's chooser (the licence gate answers
  402 there); its paste box still works.
- A page reload while the Windows window is open leaves that window open; the next Open says
  one is already open until it is closed.
