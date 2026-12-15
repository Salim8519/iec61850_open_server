# Terminal: build phases and proof plan

Planned 2026-12-15. Decision [ADR-0154](../decisions/ADR-0154-terminal-tool.md); rules
[proposed spec](../specs/proposed/terminal.md); design
[architecture/terminal.md](../architecture/terminal.md).

The terminal is built in six phases. Each phase ends with its own change record, ledger entry,
`python studio/tools/verify.py` green and the phase's tests passing. A phase never claims a
device works without a recorded run on that device. No EXE is built unless the owner asks.

## Phase 1: engine core and raw TCP

Build `terminal/session`, `wire`, `keys`, `dial`, `rawtcp`, `manager` and `api/terminalapi`.

Done 2026-12-15 (change [0251](../changes/2026/0251-terminal-engine-core.md)): the proofs below
pass on Linux under the race detector. The IED-run part of TERM-21 is shown by imports only (the
session packages cannot reach the runtime), not by a run. Windows socket codes are compiled and
vetted, not yet run on Windows.

Proof:
- Frame round trips for every type; malformed frames close the socket, never panic.
- TERM-30/31: a fake page sends 10,000 frames with duplicates, resends after a reattach and
  frames for an old epoch; the echo server receives every byte exactly once, in order, and
  nothing from the old epoch.
- TERM-20: reload in the middle of 5 MB of output resumes at the right offset; a page behind the
  ring gets SKIPPED with the exact count.
- TERM-21: a transport that panics on read ends only its session; another session and an IED
  run continue (checked with the existing runtime fake).
- TERM-51: a page that never sends FLOW; engine memory per session stays under ring + window +
  64 KB; the TCP sender is blocked, nothing is lost.
- TERM-60: upgrade without token, with a used token, with a wrong origin, without a session and
  unlicensed: 403, 401, 402 in that order, as for every route.
- TERM-61: a log scan after a scripted session finds no typed byte or output byte.

## Phase 2: SSH and credentials

Build `terminal/ssh`, `creds`, host-key store and the host-key prompt in the engine.

Proof against an in-process `x/crypto/ssh` server and, on the owner's PC, OpenSSH for Windows:
- Password, keyboard-interactive (including a second prompt), Ed25519, ECDSA and RSA keys,
  encrypted keys with passphrase, a `.ppk` v2 and v3 key.
- PTY request carries the terminal type and size; `window-change` on every resize.
- First contact asks and stores; same key connects silently; changed key blocks with nothing
  written to the channel (TERM-41). The stored file round-trips with OpenSSH `known_hosts`.
- Legacy algorithms refused by default and accepted only with the session switch (TERM-42).
- Keep-alive: a server that stops answering is reported lost after 3 x 30 s, with the reason
  (test clock, not wall time).
- TERM-13: a project saved after Remember contains no secret (byte scan for the typed password);
  deleting the session removes the Credential Manager entry (Windows test, skipped elsewhere
  with a visible reason).

Done in part 2026-12-15 (change [0254](../changes/2026/0254-terminal-ssh.md)): all of the above
against the in-process server except `.ppk` keys (not read; PuTTYgen export) and the Windows
Credential Manager run (memory twin tested; the Windows code compiles). The keep-alive test uses a
short interval instead of a test clock. Still to do on the owner's PC: OpenSSH for Windows, a real
switch or relay, Credential Manager entries seen in Windows.

## Phase 3: Telnet, serial and keys

Build `terminal/telnet`, `terminal/serial`, the remaining `keys` options and serial watching.

Proof:
- Telnet codec table tests from the RFCs: every option request and refusal, IAC IAC both ways,
  subnegotiation split across reads, CR NUL and CR LF, NAWS on resize, Active and Passive start.
- Fuzz: `go test -fuzz` on the Telnet decoder and on the frame decoder, 10 minutes each in the
  phase run; no panic, no unbounded growth. Corpus kept in `testdata`.
- Serial on Linux CI: a `socat` virtual pair for line settings and byte exactness. On the owner's
  PC: FTDI, Prolific and CH340 adapters for open, all line settings, Break, DTR/RTS, unplug
  ("Waiting for COM5") and replug of the same adapter (TERM-25), busy port message.
- TERM-35: table of Enter/Backspace/encoding settings to exact bytes, for every protocol.

Status: Telnet done (change 0255): codec tables (every request and refusal, IAC IAC both ways,
splits at every byte, CR NUL, CR LF and binary, NAWS on resize, Active and Passive), a real-socket
test, an end-to-end test through the WebSocket and 10-minute fuzz runs of the Telnet and frame
decoders. The fuzz seeds are in the tests; the generated corpus stays in the Go cache, and any
failing input would be written to `testdata`. Serial done (change 0256): fake-port tests for
every line setting, Break, busy port, XON/XOFF and the same adapter back under another COM name;
the real library on a Linux pseudo-terminal pair instead of `socat` (bytes both ways, baud, stop
bits, parity read back, far end closed). Still to do on the owner's PC: one relay or switch over
Telnet, compared with PuTTY, and the FTDI, Prolific and CH340 adapters above.

## Phase 4: the page

Build the frontend files listed in the design, the lazy xterm.js chunk, the Vite `ws: true`
proxy and the check that hides the tool where the terminal routes answer 404.

Proof:
- Vitest for layout rules TERM-01..07, focus and keys TERM-32/33, paste TERM-34, the socket
  client's seq/epoch/resend and FLOW.
- Playwright on the dev page against the real engine with a raw TCP echo server:
  - nothing between the tabs and the terminal; the terminal fills the height at 1366 x 768 and
    1920 x 1080; the sessions column folds; Full view and Esc;
  - Ctrl+S inside the terminal reaches the device as byte 0x13 and does not save the project;
  - a three-line paste asks first and sends nothing on Cancel;
  - reload in the middle of output continues without a gap or duplicate.
- Contrast: the theme colours are checked by a test against the floors in TERM-07.
- Screenshots of both themes for the owner's review, compared with the accepted design canvas.

Done in part 2026-12-15 (change [0253](../changes/2026/0253-terminal-page.md)): the node tests
above (the project uses `node --test`, not Vitest) and a Chromium run against the composed engine
with a TCP test device: connect, typed commands, reload resumes with the history, the device closes
and Enter reconnects, view only refuses, a two-line paste asks first. Still open from this list: the
1366 x 768 and 1920 x 1080 height checks, Ctrl+S as 0x13 on the wire, reload in the middle of fast
output, and the owner's screenshot review.

## Phase 5: saving, import, recording and exit

Saving with undo, the session dialog and the folders are done (changes 0252, 0253).

Build the project section with undo, the session dialog, PuTTY import, opt-in recording, the
exit prompt and tab restore.

Proof:
- TERM-10: every project in `studio/tests/fixtures` loads and saves byte-identical with this
  build; a project with `terminal` round-trips unchanged, unknown session fields kept.
- TERM-14: opening another project while three tabs are connected keeps all three connected.
- TERM-15: import from a registry export of PuTTY 0.78-0.83 sessions; unsupported settings are
  listed by name; the registry is opened read-only.
- TERM-26: start the app with three restored tabs; no socket is opened (checked by the dial
  counter and a listening test server that must see no connection).
- Python engine: a project saved by the Go engine with `terminal`, opened and saved by Python,
  loses only `terminal` (documented, TERM-63); the tool is hidden.

## Phase 6: proof before any claim

- **Byte comparison with PuTTY.** Same device, same script of keys (including Ctrl keys, arrows,
  F-keys, Backspace, Enter, 255 over Telnet), PuTTY logging "all session output" and the
  terminal's recording. The device-side capture (tcpdump on the device or a port mirror) must be
  identical for both.
- **Speed gates (TERM-53).** Added keystroke latency measured engine-in to transport-out, p99
  under 5 ms with 10 busy sessions; 20 MB of `cat` output with zero loss and no page freeze over
  100 ms; IED cadence gates of the existing speed trials unchanged with 10 busy terminals.
- **Faults.** Pull the network cable, kill the device's sshd, sleep the PC, unplug the serial
  adapter, kill the page, kill the WebSocket, fill the disk while recording. Every case ends with
  the right reason, the engine and IEDs keep running, and no byte is sent after the fault.
- **Soak.** 20 sessions (SSH, Telnet, serial, raw TCP) for 72 h with periodic output; engine
  memory and goroutine count flat (sampled hourly), no reconnect without a user action.
- **Security review.** Upgrade checks, token use, logs scanned for typed bytes and secrets,
  Credential Manager entries named and removed as designed.

## Evidence matrix

The terminal may say a device or adapter works only with a row here, recorded in the phase-6
change record with date, version and the test that ran.

| Target | Protocol | Needed for the claim |
| --- | --- | --- |
| OpenSSH (Windows and Linux) | SSH | Sign-in methods, PTY, resize, keep-alive, byte comparison |
| Dropbear (embedded) | SSH | Sign-in, legacy algorithm switch, keep-alive |
| One managed switch (owner's choice) | SSH and Telnet | CLI session, paging, Break where offered |
| One relay or gateway ASCII port | Telnet or raw TCP | Sign-in prompt, Enter setting, 255 handling |
| FTDI, Prolific, CH340 USB adapters | Serial | Line settings, Break, unplug and same-adapter reopen |

## Not in version 1

Local shell (PowerShell/cmd), SFTP/SCP file transfer, X11 forwarding, port forwarding, ZMODEM,
macros and multi-send. Each needs its own decision.
