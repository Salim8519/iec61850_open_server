# ADR-0154: Terminal tool (SSH, Telnet, serial, raw TCP) inside the Go engine

Accepted as a plan: 2026-12-15. Not built. Change [0250](../changes/2026/0250-terminal-plan.md).
Proposed spec [Terminal](../specs/proposed/terminal.md); build design
[architecture/terminal.md](../architecture/terminal.md); build and proof plan
[testing/terminal-plan.md](../testing/terminal-plan.md).

## Owner request (2026-12-15)

- "adding extra tab, that has terminals, clean, high contrast, full support for ssh, telnet,
  terminal, and main ones".
- "saving sessions with clear ip and protocols just like moba xterm".
- On the first mock-up: "Terminal should have high length, nothing above it, now feels contained
  and space on left already eating some". The reworked mock-up was accepted: "Accepted design".
- "how we make it stable, doesn't close, also doesn't send wrong commands, communicates well with
  the machine … fast and reliable, anti break, trusted. Same level of putty and mobaxterm".
- Answers to the plan questions:
  - Where it runs: "Inside the engine".
  - Local shell (PowerShell/cmd): "Later, not in v1".
  - Saved sessions: "Auto save in the project, sessions saved there, user can use terminal
    normally even if no project available".
  - License: "I believe scadabench won't allow to be used if trial finished, just keep it part
    of it, people don't care that much".

## Problem

Engineers keep PuTTY, MobaXterm and a USB-serial cable open beside ScadaBench to reach switches,
RTUs, gateways, relay ASCII ports and console ports. Their addresses already live in the project,
but the sessions do not, and nothing ties a session to the IED it reaches.

## Decision

1. **A tool, not a place.** Tools › Terminal, a tool page (ADR-0064). The five places stay.
2. **Approved layout** (owner's design canvas, 2026-12-15):
   - Saved sessions column (300 px) in folders; every row shows a protocol badge (letters, icon,
     colour) and the address as `host:port`, or the COM port and line settings, in monospace.
   - Session tabs sit directly on the terminal; nothing is between them. The terminal fills the
     rest of the height. One slim bar under it shows state, protocol, full address, encryption,
     the linked IED, Copy/Paste/Find/Save and Disconnect/Reconnect.
   - On this tool the app sidebar shows icons with labels (76 px; Settings can keep it full) and
     the sessions column folds to a 52 px strip. *Full view* hides sidebar, top bar and column
     under one dark bar with *Exit full view (Esc)*, as the big lists do.
   - The tool's header ("‹ All tools", "Terminal") moves to the top of the sessions column so
     nothing sits above the terminal. This is the one change to the ADR-0064 tool header.
3. **Runs inside the Go engine** (`studio_server`), package tree `internal/terminal`. No new
   program. Each session is its own set of goroutines with its own panic recovery: a failing
   session ends as Failed with a reason and never stops the engine, the IEDs or other sessions.
   The page only displays; it can reload or close without dropping a connection.
4. **Version 1 protocols:** SSH, Telnet, serial (COM) and raw TCP. The local shell is a later
   version and gets its own decision.
5. **Saved sessions live in the open project**, saved automatically with the project (Go-only
   key `terminal`, like `snmp` in ADR-0092; no format change). The app always has a project open,
   at first start the empty autosave project, so the terminal always works. *Connect* without
   saving is allowed. Opening another project changes the saved list; open tabs stay connected.
6. **Secrets never enter the project.** Passwords and key passphrases are kept only when the user
   ticks *Remember*, in Windows Credential Manager, named by the session id. SSH host keys are
   app data (shared by all projects), not project data.
7. **Part of the app's license.** Terminal routes pass the existing gate (403 → 401 → 402) like
   every engineering route. No separate switch or limit. A session that is already open is not
   cut when the license state changes; new sessions are refused with 402.
8. **Commands go only where the user types.** Keystrokes are numbered and written exactly once,
   in order, to the connection they were typed for (connection epoch). Nothing is queued while
   disconnected; nothing is replayed after Reconnect. Multi-line paste asks first; right-click
   never pastes; a focused terminal owns every key, so app shortcuts (Ctrl+S, Ctrl+Z) never fire
   inside it. Enter, Backspace, echo and encoding are explicit per-session settings.
9. **Stays open.** SSH keep-alive (30 s, 3 misses), TCP keep-alive on every socket, optional
   Telnet NOP. Every end has a reason in words; Reconnect is the user's (button, Enter or R).
   Auto-reconnect is a per-session option, off by default. Serial reopens the same adapter
   (by USB serial number) when it is plugged back, sending nothing. Starting the app never
   connects; last tabs come back Closed.
10. **Talks correctly.** SSH: password, keyboard-interactive, keys (Ed25519, ECDSA, RSA, PuTTY
    `.ppk` import), PTY with terminal type and size, host keys checked; old algorithms only per
    session with a "Weak encryption" chip. Telnet: full option negotiation, byte 255 escaped both
    ways, Active/Passive mode. Serial: all line settings, DTR/RTS, Break. Raw TCP untouched.
11. **Fast.** Keystrokes leave at once; output goes to the page in binary frames. A credit window
    limits what the page has not drawn: network sessions pause reading (the device waits);
    serial keeps a bounded buffer and prints a visible "N bytes skipped" line. Terminal bytes
    never use the event bus, the push stream or runtime logs.
12. **PuTTY import.** Saved sessions and host keys are read (never changed) from the PuTTY keys
    in the Windows registry; what cannot be used is listed by name.
13. **Proof before claims.** Byte-exact tests against in-process SSH/Telnet servers and a virtual
    serial pair, fault and fuzz tests, a byte comparison with PuTTY on the same device, speed
    gates and a 72 h soak. Device support is claimed only from recorded evidence.

## Dependencies (new, pinned; measured 2026-12-15)

| Module | Version | Licence | Why this version |
| --- | --- | --- | --- |
| `golang.org/x/crypto` (`ssh`, `ssh/knownhosts`) | v0.38.0 | BSD-3-Clause | Already in `go.sum`; becomes direct |
| `go.bug.st/serial` (+ `creack/goselect` v0.1.2) | v1.6.4 | BSD-3-Clause (MIT) | v1.7+ needs Go 1.26 |
| `github.com/coder/websocket` | v1.8.15 | ISC | v1.8.16 needs Go 1.26 |
| `@xterm/xterm`, `addon-webgl`, `addon-fit`, `addon-search` | 6.0.0, 0.19.0, 0.11.0, 0.16.0 | MIT | Current; bundled, loaded only when the tool opens |

`golang.org/x/text` v0.25.0 (already linked) becomes a direct requirement for the CP437 and
Latin-1 session encodings. The engine stays on Go 1.24 and `golang.org/x/sys` v0.41.0. Moving to Go 1.26 for the newer
versions is a separate decision. Licences are added to the third-party notices with the code.

## Measured cost

- `studio_server.exe` today (release flags `-H windowsgui -s -w`, windows/amd64): 19.25 MB.
  With the three Go libraries linked and used: 19.93 MB (+0.68 MB, +3.5%). The terminal's own
  code is estimated at 4,000-5,000 lines (+4% on today's 104,906 lines of engine code).
- A separate terminal program with the same libraries would be 6.32 MB on its own.
- xterm.js and its addons: about 800 KB (205 KB compressed), split into their own chunk.
- No goroutine runs and no memory is held while no session is open.

## Rules this changes or touches

- `docs/design/interactions.md` "no terminal commands in user flows" stays true: no ScadaBench
  feature may need the terminal. The terminal is an optional expert tool.
- ADR-0031/0057/0138 (commands to real IEDs): the terminal is a direct channel the user types
  into, like PuTTY. It sends only the user's own keystrokes and pastes, under rule 8.
- `docs/design/layout.md` gains the Terminal tool layout and the icons-only sidebar on this tool
  when the tool is built, not before.
- Python engine (frozen): no terminal routes; `GET /api/v1/terminal/tabs` answers 404, so the
  page hides the tool. Like `project.snmp`, the frozen Python engine does not keep
  `project.terminal` when it saves a project; this is stated in the tool's help and the release
  notes.

## Compatibility

Projects without `terminal` load and save byte-identical. No route, event or project field of an
existing feature changes. Development and the packaged app run the same Go code and the same
bundled xterm.js; Vite's `/api` proxy forwards WebSockets (`ws: true`) so the dev page reaches the
same endpoint.

## Alternatives rejected

- Separate `studio_term.exe`: 6.3 MB more, another program to sign and pass the antivirus check
  (ADR-0130), and no stability gain over per-session isolation inside the engine.
- Bundling PuTTY or OpenSSH: more programs, no control over safety rules, antivirus exposure.
- Terminal bytes over the SSE/push stream: one direction only and it would slow IED values.
- Sessions per PC only (PuTTY style): the owner chose the project, so sessions travel with it.
