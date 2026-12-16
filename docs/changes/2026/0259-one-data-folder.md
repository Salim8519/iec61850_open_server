# 0259 The app reopens the project you had open last

Date: 2026-12-16. Owner: "when user opens the app, sometimes it reopens old project, it forgets
which project opened last time, even if no project were opened, it opens old one, check why
first", then "agreed, do the work" for all four fixes. Decision
[ADR-0157](../../decisions/ADR-0157-one-data-folder.md). Layer: Go engine and launchers, dev
tools, page, docs.

## Cause

1. Each way of starting ScadaBench kept its own data folder and reopened its own last project:
   installed (`%LOCALAPPDATA%\ScadaBench\data`, or `data` beside the exe), each portable exe
   (`ScadaBench-data` beside it), development (`studio/data`).
2. With auto save off, opening a file, New project and Close project were not written, so the
   next start reopened the project before them.
3. `run_dev.py` started the Python engine without folding the Go engine's journal.

## Change

- **One data folder** (`store/datafolder`, `cmd/studio_server/paths.go`,
  `cmd/scadabench_portable/main.go`): every launch without `--data-dir` uses
  `%LOCALAPPDATA%\ScadaBench\data`; the portable exe keeps staging its programs beside itself.
- **Adopted once** (`datafolder.Adopt`, `adoptLegacy`): while the shared folder has no working
  project, the engine copies the project, journal, preferences, tool settings, recovery, SNMP
  MIBs, terminal host keys and run history from the `data` folder beside the exe or the folder
  `SCADABENCH_ADOPT_DATA` names (portable `ScadaBench-data`, development `studio/data`), holding
  both folders' leases. Nothing is replaced, moved or deleted; the result is logged.
- **Opening, New and Close are saved with auto save off** (`project/service`:
  `commitReplacement`, `persist`): written at once like Save, nothing left unsaved; edits still
  wait for Save. The auto save tip says so.
- **Settings › About shows the data folder** (from `GET /api/v1/files`) with a sentence on why.
- **Development** (`tools/dev_data.py`, `run_dev.py`, `run_dev_engine.py`): both launchers use the
  app's folder; `run_dev.py` runs `studio_server --fold-journal` before Python, which also adopts
  `studio/data` when needed. READMEs updated.

## Evidence

- Go: `datafolder` tests (names agree with the stores, default folder, copy once without
  replacing or touching the old folder, nothing copied without a project, never itself);
  `project/service` tests: New and Open with auto save off reach the disk and leave nothing
  unsaved, later edits do not, auto save on still journals (both new tests fail without the
  fix); portable and server command tests; `GOOS=windows go vet` of both commands.
- Whole Go suite in short mode on Linux: the same failures before and after the change (Windows
  and Python-parity tests that need Windows or Python), none new.
- Python: `test_dev_data.py` (folder, adoption variable, fold only when needed, both launchers);
  existing dev launcher tests pass.
- Chromium: Settings › About lists the data folder and the sentence.

## Limitations

- Not yet run on Windows: the adoption of an older portable or development folder and the
  shared lease between the installed app, a portable copy and development need one start each
  on the owner's PC. A copy still running on an older folder delays its adoption to a later start.
- A portable copy on a USB stick now keeps its project on each PC, not on the stick.
- Logs and the window's browser profile start fresh in the shared folder; older ones stay where
  they were.
