# Substation Studio

Portable browser-based IEC 61850 laboratory simulator. Development is in progress.

Read ../AGENTS.md and ../docs/INDEX.md before changing this application.
Verify structure with `python studio/tools/verify.py` from the repository root.
The original repository demonstration remains available independently.

See [native build instructions](native/README.md) for normal and isolated builds.

Run `start-studio.cmd` from the repository root. This is the single development
entry point: it starts current backend source and Vite in one console, opens the
browser, applies frontend edits through HMR and restarts on Python changes. It
uses the app's own data folder, `%LOCALAPPDATA%\ScadaBench\data` (ADR-0157; `studio/data`
is copied in once), so development opens the app's last project; Ctrl+C stops only the
frontend/backend trees it started.

Run `stop-studio.cmd` from the repository root to stop every ScadaBench process on this PC
(app, engine, workers, dev launchers, Vite); `stop-studio.cmd --dry-run` only lists them. The
network helper is never stopped.

After native C++ changes, build `studio/native/build/Release`; the development
backend watches that worker and restarts when the executable is replaced. Launch
a frozen preview directly from its `studio/dist/.../SubstationStudio.exe` path.
