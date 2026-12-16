# ADR-0157: One data folder for every launch; opening, New and Close are always saved

Accepted: 2026-12-16. Owner, 2026-12-16: "when user opens the app, sometimes it reopens old
project, it forgets which project opened last time, even if no project were opened, it opens old
one", then, after the four proposed fixes, "agreed, do the work". Change
[0259](../changes/2026/0259-one-data-folder.md). Supersedes the data-folder part of ADR-0063 and
ADR-0083 (portable data beside the exe) and amends ADR-0139 (auto save off).

## Problem

ScadaBench reopens the working copy `autosave.scadabench` of its data folder. Each way of
starting it had its own folder: installed in `%LOCALAPPDATA%\ScadaBench\data` (or a `data`
folder beside the exe when one existed), each portable exe in `ScadaBench-data` beside itself,
development in `studio/data`. Starting another way reopened that folder's older project. With
auto save off, opening a file, New and Close were only marked unsaved, so the next start brought
back the project the user had left. `run_dev.py` started Python without folding the Go journal.

## Decision

1. **One folder**: without `--data-dir`, every launch uses `%LOCALAPPDATA%\ScadaBench\data`
   (`store/datafolder.Default`). The portable exe still stages its programs in
   `ScadaBench-data\app\<hash>` (stable firewall paths) but passes the shared folder. Development
   (`tools/dev_data.py`) passes it too. Without `LOCALAPPDATA` (not Windows) the old folder stays.
   `--data-dir` still wins (tests, explicit choice). The data-folder lease keeps one engine per
   folder: a second launch shows the running window, as two installed copies already did.
2. **Adopted once, never moved**: when the shared folder has no working project, the engine
   (holding both leases) copies the working project, its journal, preferences, tool settings,
   `recovery`, `snmp`, `terminal` and `logs\runs.jsonl` from an older folder: the `data` folder
   beside the exe, or the one `SCADABENCH_ADOPT_DATA` names (the portable exe's
   `ScadaBench-data`, development's `studio/data`). Nothing in either folder is replaced or
   deleted; a folder another ScadaBench still runs on is left for a later start; it is logged.
3. **Opening a project, New project and Close project are saved even with auto save off**: they
   choose which project is open, they are not edits. With auto save off the new project is
   written at once like Save (snapshot flushed, no journal line, nothing left unsaved); edits
   still wait for Save. With auto save on nothing changes (journal, then snapshot).
4. **Settings › About shows the data folder** (`GET /api/v1/files`, ADR-0156).
5. **Development hands Go's journal to Python** whichever launcher starts Python: `run_dev.py`
   runs `studio_server --fold-journal` first, which also adopts `studio/data` when needed.

## Compatibility

Projects are never lost: older folders stay as they were and are adopted once. A portable copy
on a USB stick now keeps its project on the PC it runs on (the stick holds the programs); two
PCs no longer share a project through the stick. Logs, caches and the window's browser profile
start fresh in the shared folder; old logs stay in the old folder (append-only history is not
moved). The Python engine's own default folder rule is unchanged (it is only started with
`--data-dir`). Auto save off now writes the opened, new or closed project at once.
