# Terminal: build design

Planned, not built. Decision [ADR-0154](../decisions/ADR-0154-terminal-tool.md); rules in the
proposed spec [Terminal](../specs/proposed/terminal.md) (`TERM-xx`); phases and proof in
[testing/terminal-plan.md](../testing/terminal-plan.md).

## Data path

```
xterm.js (page)  ──WebSocket, binary frames──►  terminalapi  ──►  session actor  ──►  transport
   draws only        one socket per tab          403/401/402       owns the state      ssh | telnet
                                                 + tab token       per session         serial | rawtcp
```

- The **session actor** owns everything about one connection: state, epoch, input sequence,
  output ring, credit window, keep-alive timers and the reason for its end. It runs in its own
  goroutines with `recover`, like `runtime/actor.go`; a panic ends only that session as Failed.
- A **transport** turns the actor's bytes into a protocol and back. It never sees the page.
- **terminalapi** checks the request, opens or attaches a tab and pumps frames. It holds no
  session state, so a dropped socket loses nothing.
- The **page** draws output, sends keys, and reports what it has drawn. It never decides whether
  a connection is alive.

## Opening a tab

1. `POST /api/v1/terminal/tabs` with `{"session": {...}}`: a saved session or one typed for
   *Connect* (later also the password typed now, never stored unless *Remember*). The route
   passes the normal gate (loopback and origin 403, session 401, license 402). Wrong input is a
   400 in words; the 33rd tab is a 409.
2. The engine creates the actor, starts connecting and answers `201 {"tab": {...}, "token"}`;
   the tab carries `id`, `name`, `protocol`, `address`, `state`, `reason`, `words`, `epoch`.
   The token is random, single-use and lives 30 s.
3. The page opens `GET /api/v1/terminal/socket?tab=<id>&token=<token>&after=<offset>`. The
   upgrade passes the same gate, then requires `Origin` to be exactly the dev page (development)
   or this server (packaged), consumes the token and attaches the socket to the actor. A reload
   asks for a fresh token with `POST /api/v1/terminal/tabs/<id>/attach`.
   `GET /api/v1/terminal/tabs` lists open tabs; `DELETE /api/v1/terminal/tabs/<id>` closes one.
4. `after` is the last output offset the page drew (0 for a new tab). The actor replays from the
   ring; if the ring no longer holds that offset it sends `SKIPPED n` first (TERM-20).

One socket per tab keeps a slow tab from holding up others. At most one socket is attached to a
tab; a second attach replaces the first, which is closed with reason "opened elsewhere".

## Frames

Binary WebSocket messages. Byte 0 is the type; integers are big-endian unsigned.

| Direction | Type | Body | Meaning |
| --- | --- | --- | --- |
| engine → page | `0x01 OUTPUT` | offset u64, bytes | Device output starting at this stream offset |
| engine → page | `0x02 STATE` | JSON | State, reason, epoch, address, cipher, host-key prompt |
| engine → page | `0x03 ACK` | epoch u32, seq u32 | Input up to `seq` was written to the device |
| engine → page | `0x04 SKIPPED` | count u64 | Output not kept or not drawn; page prints a line |
| engine → page | `0x05 REFUSED` | epoch u32, seq u32, reason | Input not sent (old epoch, not connected, view only) |
| page → engine | `0x11 INPUT` | epoch u32, seq u32, bytes | Keys or confirmed paste |
| page → engine | `0x12 RESIZE` | cols u16, rows u16 | Window size; SSH `window-change`, Telnet NAWS |
| page → engine | `0x13 FLOW` | drawn offset u64 | Page has drawn up to here; frees credit |
| page → engine | `0x14 CONTROL` | JSON | Disconnect, Reconnect, Break, host-key answer, view only |

STATE also carries `seq`, the last input number the current connection took or refused: a page
that starts again (a reload, or taking the tab back from another window) continues after it, so a
new key is never taken for a resend. A state change sends the output before it first, so the
device's last words come before "Closed by the device".

Text JSON is used only for STATE and CONTROL, which are rare. Output and input are raw bytes:
no base64, no per-keystroke JSON.

## Input: exactly once, only to its connection (TERM-30, TERM-31)

- The page numbers INPUT frames per tab: `seq` starts at 1 for each `epoch` and grows by one.
  A frame carries at most 64 KB (the page splits a paste); at most 1 MB may wait to be written.
- The actor keeps the last written `seq` for the last 16 epochs. A frame with `seq <=` that was
  already written and is only acknowledged again; a refused `seq` is refused again; a gap
  (`seq > last + 1`) is a page bug and closes the socket (never written out of order).
- `epoch` increases at every Connect/Reconnect. Input with another epoch, or arriving while the
  state is not Connected, is answered REFUSED and dropped. The page prints
  "Not connected: not sent" in the tab. There is no queue anywhere.
- The page keeps unacknowledged frames and resends them after a socket reattach; because of
  `lastSeq` a resend is never written twice.
- Writes to the transport are one `Write` per frame, in order, from one writer goroutine per
  connection, so a device that stops reading never blocks the page's FLOW frames.
- REFUSED reasons: `old_connection`, `not_connected`, `view_only`, `not_sent` (the connection
  ended before the frame was written).

## Output, memory and back-pressure (TERM-50, TERM-51)

- Each actor owns a 4 MB ring of output with a stream offset. The ring is the reload buffer and
  the only output copy in the engine.
- Credit window 256 KB: the actor sends OUTPUT only while `sent - drawn < window`. FLOW frames
  move `drawn` forward.
- When the window is full, network transports stop reading the socket; TCP flow control makes
  the device wait and no byte is lost. A serial port cannot be paused, so the actor keeps reading
  into the ring; if the page falls more than the ring behind, the oldest bytes go and the page
  receives SKIPPED with the exact count.
- Output after a quiet spell is sent at once (echo is never delayed); while output keeps
  coming it is gathered into frames at most 16 ms apart, or sooner when 32 KB are waiting.
  Input is never delayed: `TCP_NODELAY` is set and each INPUT is written at once.
- Terminal bytes never touch `events`, `push` or the runtime log (TERM-52).

## Session states

`Connecting → Connected → Closed | Failed`, plus `Waiting` (STATE `waiting`, serial unplugged:
the session's `Waiter` watches the port list and reconnects when the same adapter is back;
Disconnect stops it, `session/waiting.go`). While
connecting, a question may be open (STATE `ask`: `hostkey_new`, `hostkey_changed` or `secret`
with its prompts); the page answers with CONTROL `{"op": "answer", "id", "choice", "answers",
"remember"}` and the connect limit is paused until then (`session/ask.go`). A session with
`auto_reconnect` counts down after a lost link (STATE `retry_at`, 5/10/20/30 s, at most 30 tries,
`session/retry.go`); Disconnect stops it. Every transition to Closed or Failed carries one reason
code and its words:

| Code | Words |
| --- | --- |
| `peer_closed` | Closed by the device |
| `keepalive_lost` | No answer from host:port |
| `net_lost` | Network lost (connection reset, aborted, unreachable) |
| `resume_from_sleep` | PC was asleep |
| `port_gone` | Cable unplugged (COMn) |
| `auth_refused` | Sign-in refused |
| `hostkey_changed` | Host key changed: not connected |
| `connect_timeout` | No answer from host:port in 10 s |
| `refused` | Connection refused by host:port |
| `unreachable` | No route to host:port |
| `address_gone` | This PC no longer has the address chosen to connect from |
| `connect_failed` | Could not connect to host:port (the system's reason) |
| `user` | Disconnected by you |
| `internal` | Terminal error (session ended; ScadaBench keeps running) |

Sleep is detected by a monotonic-vs-wall clock jump on the SSH keep-alive tick.
Windows socket errors are named from their Winsock codes (`dial/errno_windows.go`).

Local echo `auto` is on for raw TCP and off for SSH, as PuTTY does; on Telnet it is on exactly
while the device has not agreed to ECHO (`session.DeviceEcho`, change 0255). PuTTY's local line
editing for raw and Telnet is not built.

## Transports

| Package | Library | Notes |
| --- | --- | --- |
| `terminal/ssh` | `x/crypto/ssh` | Password, keyboard-interactive and key file sign-in; PTY request with `TERM`, size, erase key and UTF-8 mode; `window-change`; RFC 4335 break; keep-alive `keepalive@openssh.com` 30 s x 3; agent off; host keys via `knownhosts` file in app data, asking for the trusted key type; modern algorithms only unless the session allows old ones; agreed algorithms read from the server's clear KEXINIT for the status bar. No `.ppk` reader yet |
| `terminal/telnet` | own codec | RFC 854/855/857/858/1091/1073/856 with RFC 1143 states (no loops); asks WILL NAWS, WILL TTYPE, DO ECHO, WILL/DO SGA (Active at once, Passive after the device's first negotiation), accepts BINARY both ways, refuses the rest; IAC doubled both ways; CR alone sent as CR NUL unless binary, CR NUL read as CR; TTYPE answered with the session's type; NAWS on agreement and resize; IAC BRK; optional IAC NOP keep-alive. Reads never wait for a write: answers and NOPs go from their own goroutine. DM/Synch, NEW-ENVIRON and LINEMODE are not used |
| `terminal/serial` | `go.bug.st/serial` v1.6.4 | Line settings and DTR/RTS on open, Break 400 ms, XON/XOFF done by ScadaBench (the library cannot set RTS/CTS, so it is not offered), plain words for a busy or missing port, port list with USB VID/PID/serial number (`GET /terminal/ports`), unplug seen as the port gone, then a `Waiter` polling the list each second reopens the same adapter (USB serial number, else port name) without sending |
| `terminal/rawtcp` | `net` | Bytes unchanged |
| `terminal/dial` | `net.Dialer` | Binds the chosen card address (ADR-0123, like the SCADA master), 10 s timeout, TCP keep-alive 15 s, `TCP_NODELAY` |

## Saved sessions in the project

Project key `terminal`, Go engine only (as `snmp`, ADR-0092): kept by `project/snapshot.go` and
`project/restore.go`, edited through `project/service/terminal.go`, undo label
"Terminal session change". Shape:

```json
"terminal": {
  "folders": [{"id": "f1", "name": "Bay 1"}],
  "sessions": [{
    "id": "t7", "folder": "f1", "name": "Bay 1 switch", "protocol": "ssh",
    "host": "10.10.1.22", "port": 22, "user": "admin", "auth": "password",
    "ied": "IED_BAY1", "card": "", "term": "xterm-256color",
    "enter": "cr", "backspace": "del", "echo": "auto", "encoding": "utf-8",
    "legacy_algorithms": false, "auto_reconnect": false
  }]
}
```

Telnet sessions add `telnet_mode` (`active` default, `passive`) and `keepalive_s` (seconds
between NOPs, 0 for none, at most 3600); SSH's keep-alive is fixed at 30 s. Serial sessions use
`serial_port`, `usb_serial`, `baud`, `data_bits`, `parity`, `stop_bits`, `flow` (`none`,
`xonxoff`), `dtr`, `rts` (`on`, `off`) instead of host fields. Unknown fields are kept as written. No secret field exists;
the validator rejects any key named like a secret.

Edits are one item at a time (`POST/PUT/DELETE /api/v1/terminal/saved/sessions/{id}` and
`.../folders/{id}`), applied by `saved.PutSession`/`DeleteSession`/`PutFolder`/`DeleteFolder`
inside `Service.UpdateTerminal` under the project mutation lock. Entries this build cannot use
(a newer protocol, a hand edit) are listed with `problem` and stay stored byte for byte while
other entries change. Deleting a folder deletes its sessions; the page asks first and Undo
brings them back. Host keys are in
`<data>/terminal/known_hosts`. Remembered secrets are Credential Manager entries named
`ScadaBench/terminal/<project-id>/<session-id>`, created and removed by `terminal/creds`
(`creds_windows.go`; other systems answer "not available").

## Packages

| Path | Responsibility |
| --- | --- |
| `internal/terminal/session` | Actor, states, reasons, ring, credit, input sequencing, keep-alive, restore list |
| `internal/terminal/wire` | Frame encode/decode, nothing else |
| `internal/terminal/keys` | Enter/Backspace/encoding byte rules |
| `internal/terminal/paste` | Line count and control-character report for the paste prompt (shared rules with the page) |
| `internal/terminal/{ssh,telnet,serial,rawtcp,dial}` | Transports |
| `internal/terminal/creds` | Credential Manager |
| `internal/terminal/puttyimport` | Read-only registry import of sessions and host keys |
| `internal/terminal/saved` | Saved-session schema and validation (no persistence) |
| `internal/terminal/manager` | Tab table, open/attach/close, limit 32, shutdown, project switch |
| `internal/api/terminalapi` | Routes and WebSocket pump |
| `internal/project/service/terminal.go` | Project section read/write with undo |

Domain packages (`session`, `wire`, `keys`, `paste`, `saved`) import no HTTP, store or
networking code. Every file stays under 300 lines.

Frontend:

| Path | Responsibility |
| --- | --- |
| `src/api/terminal.ts` | Open, attach, saved-session calls |
| `src/api/terminalSocket.ts` | Frames, seq/epoch, resend after attach, FLOW |
| `src/features/tools/terminal/TerminalTool.tsx` | Tool layout |
| `src/features/tools/terminal/SessionList.tsx` | Folders, rows, fold to strip |
| `src/features/tools/terminal/TerminalTabs.tsx` | Tabs on the terminal |
| `src/features/tools/terminal/TerminalView.tsx` | xterm.js host, focus and keys |
| `src/features/tools/terminal/StatusBar.tsx` | State, address, actions |
| `src/features/tools/terminal/SessionDialog.tsx` | New/edit session |
| `src/features/tools/terminal/PastePrompt.tsx` | Multi-line paste prompt |
| `src/features/tools/terminal/HostKeyPrompt.tsx` | First contact and changed key |

xterm.js and its addons are a lazy chunk loaded when the tool opens.

## Development and packaged parity (TERM-65)

- Same Go code, same routes, same frames, same xterm.js files from `package-lock.json`.
- `vite.config.ts` proxy for `/api` gets `ws: true`, so the dev page reaches the engine's socket.
- Packaged policy `connect-src 'self'` already allows the same-origin `ws:` upgrade in Chromium;
  the build checks it with a test rather than assuming it.
- No dev-only switch changes terminal behaviour.

## Shutdown and restore

- On exit the manager closes each session cleanly (SSH channel close, Telnet socket close,
  serial DTR as configured), with 2 s total, then the engine stops.
- The manager writes the open-tab list (session ids and names only) to app data. At start the
  tabs come back Closed; nothing connects (TERM-26).
