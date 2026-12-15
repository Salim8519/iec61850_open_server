# 0251 Terminal phase 1: engine core, raw TCP, routes and WebSocket

Date: 2026-12-15. Owner, after the plan (change 0250): "Start building". Phase 1 of
[testing/terminal-plan.md](../../testing/terminal-plan.md), decision
[ADR-0154](../../decisions/ADR-0154-terminal-tool.md). Layers: Go engine (new
`internal/terminal/*`, `internal/api/terminalapi`, `app/wire_terminal.go`, `compose.go`,
`shutdown.go`), module requirements, release licence list, docs. No page yet: nothing changes
for users until phase 4 adds the tool to Tools.

## Change

- **Tab actor** (`terminal/session`): states Connecting/Connected/Closed/Failed with one reason
  and words for every end; a new epoch per connection; per-connection reader and writer
  goroutines and a single page sender, each with panic recovery that fails only its tab.
- **Exactly-once input**: numbered frames per epoch, written once and in order, acknowledged;
  resends re-acknowledged, never rewritten; input for another epoch, while connecting or closed,
  or in view only is refused and dropped (no queue). Input waiting when a connection ends is
  refused as `not_sent`.
- **Output**: a ring that grows to 4 MB per tab with stream offsets (reload resumes; what is gone
  is counted in SKIPPED); a 256 KB credit window (the device waits instead of the engine growing;
  serial-like transports keep reading and count what the page missed); output after a quiet
  spell is sent at once, busy output at most every 16 ms or per 32 KB.
- **Keys** (`terminal/keys`): Enter CR/LF/CRLF, Backspace DEL/^H, UTF-8/Latin-1/CP437, local
  echo (auto is on for raw TCP, as PuTTY's raw mode).
- **Raw TCP** (`terminal/rawtcp`, `terminal/dial`): 10 s connect limit, TCP keep-alive
  (15 s, 5 s, 3 probes), no Nagle delay, optional card address to leave from; Winsock and POSIX
  errors named (refused, unreachable, address gone, keep-alive lost, reset).
- **Tabs** (`terminal/manager`): at most 32, one-time socket tokens (30 s), close, shutdown of all
  tabs within 2 s when the engine stops (`Engine.Close`).
- **Routes** (`api/terminalapi`, Go only; Python answers 404): `GET/POST /api/v1/terminal/tabs`,
  `POST .../tabs/{id}/attach`, `DELETE .../tabs/{id}`, `GET .../socket` (WebSocket after the shared
  403/401/402, plus exact same-origin `Origin` and the token). SSH, Telnet and serial are refused
  in words until their phases.
- **Dependencies**: `github.com/coder/websocket` v1.8.15 (ISC) added, its licence in
  `packaging/third_party/go-licenses/coder-websocket` and `go_release_steps.py`;
  `golang.org/x/text` v0.25.0 (already linked) is now a direct requirement. Go stays 1.24.
- **Docs**: build design (routes, input and flush rules, reasons, echo), spec build status and
  TERM-50/TERM-63 test names, ADR dependency note, plan status, API reference, file map.

## Evidence

- `go test -race` on `internal/terminal/...` and `internal/api/terminalapi` passes (three runs):
  TERM-11, 20, 21, 22, 30 (10,000 frames with duplicates and a reload), 31, 35, 36, 45, 46
  (leaves from 127.0.0.2; a missing address is refused), 50, 51 (4 MB through a 64 KB window,
  nothing lost, engine memory bounded), 52, 60 (403/401/402, token, origin), 61 (no typed or received
  bytes and no user name in logs), 64; ring, manager and schema tests. The frame decoder fuzz
  target ran 20 s (2.5 million inputs) without a failure.
- `GOOS=windows go vet` passes for the new packages (Winsock error codes compile).
- `TestEveryPythonRouteServed` passes against the Flask app with the terminal routes as Go only.
- `studio_server.exe` (windows/amd64, release flags): 20,188,672 bytes before, 20,444,160 after
  (+249 KB, +1.3%).
- `python studio/tools/verify.py`: file lengths, architecture, documentation, history,
  specifications, offline interface and GOOSE engine pass. The Go engine suite has 57 failing
  tests on this Linux machine (Windows helpers, native workers, CPython differences); the same 57
  fail at the previous commit, so none is new.

## Limitations

- Not run on Windows yet: Winsock error naming, keep-alive timing and the WebSocket through the
  packaged page policy are compiled and unit-tested only.
- No page: the tool is not visible. The Vite proxy still needs `ws: true` (phase 4).
- TERM-21's "IED run keeps going" is shown by imports (the session packages cannot reach the
  runtime), not by a run with IEDs.
- Sleep detection (`resume_from_sleep`) and PuTTY-style local line editing are not built yet.
