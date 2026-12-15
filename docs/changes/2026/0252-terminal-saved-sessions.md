# 0252 Terminal saved sessions in the project

Date: 2026-12-15. Owner: "Auto save in the project, sessions saved there, user can use terminal
normally even if no project available" and "Do all". Phase 4 groundwork of
[testing/terminal-plan.md](../../testing/terminal-plan.md), decision
[ADR-0154](../../decisions/ADR-0154-terminal-tool.md). Layers: Go engine only (project section,
service, terminal routes). The Python engine drops the key, as agreed for Go-only sections.

## Change

- **Project key `terminal`** (Go only, like `snmp`): kept by `project/restore.go`, left out of the
  public snapshot by `project/snapshot.go`; projects that never used the Terminal have no key.
- **`project/service/terminal.go`**: `Terminal()` and `UpdateTerminal(change)`; every edit is a
  normal project change (saved, announced, undo step "Terminal session change" while the IEDs are
  stopped; allowed while they run).
- **`terminal/saved/section.go`**: one-item edits for sessions and folders; checked fields are
  written over the body so keys from a newer build stay; secret-named keys (password, passphrase,
  secret, private, token, credential) are refused; ids are 1-40 letters, digits, `-` or `_`; at most
  1000 sessions and 200 folders; a session this build cannot use is listed with its problem and
  kept unchanged; deleting a folder deletes its sessions.
- **Routes**: `GET /api/v1/terminal/saved`; `POST/PUT/DELETE .../saved/sessions[/{id}]`;
  `POST/PUT/DELETE .../saved/folders[/{id}]` (engine-chosen ids on POST).
- **Test fix**: two session tests read the fake device before its reader had stored the bytes
  (a race in the test, seen once); they now wait for the bytes.

## Evidence

- `go test` on `internal/terminal/...`, `internal/api/terminalapi`, `internal/project/...` passes;
  `-race -count=10` on the session tests passes.
- TERM-10 `TestProjectsWithoutTerminalStayByteIdentical`, TERM-12
  `TestSessionsChangeWhileRunningWithUndo`, `TestSavedSessionsSurviveExportAndReopen`,
  `TestSavedSessionsRoundTrip`, `TestSavedSessionsRefuseSecretsAndBadInput`,
  `TestUnusableSessionsStayAsStored`, `TestUnknownKeysAreKept`.
- `TestEveryPythonRouteServed` passes with the new routes as Go only.

## Limitations

- No page yet (next change). Credential Manager comes with SSH.
