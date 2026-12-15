# Proposed spec: Terminal (SSH, Telnet, serial, raw TCP)

> **Proposed.** Planned behaviour, not a capability. Agreed with the owner on 2026-12-15
> ([ADR-0154](../../decisions/ADR-0154-terminal-tool.md)). Build design:
> [architecture/terminal.md](../../architecture/terminal.md). Build and proof plan:
> [testing/terminal-plan.md](../../testing/terminal-plan.md).

## Purpose

Reach switches, RTUs, gateways, relay ASCII ports and console ports from ScadaBench with the
reliability people expect from PuTTY and MobaXterm, with sessions saved in the project next to
the IEDs they reach.

## Behaviour contract

- **Place.** Tools › Terminal. Saved sessions on the left in folders, session tabs directly on
  the terminal, one status bar under it. The terminal fills the height; nothing sits above it.
- **Clear identity.** A session is always shown with its protocol badge (letters, icon, colour)
  and its address in monospace: `admin@10.10.1.22:22`, `10.10.1.21:23`, `COM3 · 9600 8N1`.
- **Saving.** Sessions are saved automatically in the open project (never passwords). Any
  project works, including the empty start project. *Connect* works without saving.
- **Stability.** Sessions live in the engine. A page reload, a closed window that keeps the app
  running, or a UI error drops nothing. Every end has a reason in words. Reconnect is the user's.
- **No wrong commands.** Keys reach the device once, in order, only for the connection they were
  typed for, only from the visible focused terminal. Multi-line paste asks first.
- **Correct protocols.** Settings for Enter, Backspace, echo and encoding are explicit per
  session; SSH, Telnet and serial follow their standards byte for byte.
- **Fast and bounded.** Keystrokes leave at once; output is batched; memory per session is
  bounded and any skipped output is announced.
- **Trusted.** Host keys checked, secrets only in Windows Credential Manager, no keystrokes or
  output in logs, the app's license gate applies.

## Rules

| ID | Rule | Enforced by (planned) |
| --- | --- | --- |
| TERM-01 | Terminal is a tool in Tools (card and route), not a sixth place. | `studio/tests/frontend/terminalPlace.test.ts::terminal is a tool, not a place` |
| TERM-02 | The tab strip touches the terminal; nothing sits between them; one status bar below; the terminal takes the remaining height. | `studio/tests/frontend/terminalLayout.test.ts::nothing sits between the tabs and the terminal` |
| TERM-03 | On this tool the app sidebar shows icons only (72 px, the narrow layout's rule); the sessions column (300 px) folds to a 52 px strip and the fold is remembered. | `studio/tests/frontend/terminalLayout.test.ts::sidebar and sessions column fold and are remembered` |
| TERM-04 | Full view hides sidebar, top bar and sessions column under the app's full view bar with Exit full view; it is remembered. | `studio/tests/frontend/terminalLayout.test.ts::full view leaves only the terminal and its bar` |
| TERM-05 | List rows, tabs and the status bar show the protocol badge and the address (`user@host:port`, `host:port` or COM settings) in monospace. | `studio/tests/frontend/terminalIdentity.test.ts::every session shows protocol and address` |
| TERM-06 | State is words, symbol and border: Connecting dotted, Connected solid, Closed dashed, Failed double; colour never alone. | `studio/tests/frontend/terminalIdentity.test.ts::states differ by words, symbol and border` |
| TERM-07 | Dark high-contrast (default) and light terminal themes; every terminal colour at least 10:1 (dark) and 6.5:1 (light); forced-colors mode is followed. | `studio/tests/frontend/terminalThemes.test.ts::terminal colours meet their contrast floors` |
| TERM-10 | Sessions and folders are saved in the open project under the Go-only key `terminal`; projects without it load and save byte-identical. | `studio/engine/internal/project/service/terminal_test.go::TestProjectsWithoutTerminalStayByteIdentical` |
| TERM-11 | The terminal works with any open project, the empty start project included; Connect works without saving a session. | `studio/engine/internal/api/terminalapi/open_test.go::TestConnectWithoutASavedSession` |
| TERM-12 | Saved sessions can be added and edited while IEDs run; the edit is a normal project change with undo. | `studio/engine/internal/project/service/terminal_test.go::TestSessionsChangeWhileRunningWithUndo` |
| TERM-13 | No password, passphrase or private key is ever stored in the project; Remember writes Windows Credential Manager under the session id; deleting the session deletes it. | `studio/engine/internal/api/terminalapi/secrets_test.go::TestSecretsNeverReachTheProject` |
| TERM-14 | Opening another project changes the saved list; open tabs stay connected. | `studio/engine/internal/api/terminalapi/project_switch_test.go::TestOpenTabsSurviveAProjectSwitch` |
| TERM-15 | PuTTY sessions and host keys are imported read-only from the registry; unsupported settings are listed by name. | `studio/engine/internal/terminal/puttyimport/import_test.go::TestImportListsWhatItCannotUse` |
| TERM-20 | Sessions run in the engine; a page reload resumes from its last output offset; output older than the buffer is announced with a "N bytes not kept" line. | `studio/engine/internal/terminal/session/resume_test.go::TestReloadResumesFromTheLastOffset` |
| TERM-21 | A panic or protocol error ends only its own session as Failed with a reason; the engine and other sessions continue. | `studio/engine/internal/terminal/session/supervisor_test.go::TestOneFailingSessionLeavesTheOthers` |
| TERM-22 | Every end carries a reason in words (closed by the device, no answer for N s, network lost, PC was asleep, cable unplugged, sign-in refused, host key changed); output is kept. | `studio/engine/internal/terminal/session/reasons_test.go::TestEveryEndHasAReason` |
| TERM-23 | Keep-alive: SSH every 30 s, lost after 3 misses; TCP keep-alive 15 s on every socket; Telnet NOP per session option. | `studio/engine/internal/terminal/ssh/keepalive_test.go::TestSilentPeerIsLostAfterThreeMisses` |
| TERM-24 | Reconnect only by the user (button, Enter or R in a closed tab); auto-reconnect is per session, off by default, with a visible countdown. | `studio/engine/internal/terminal/session/reconnect_test.go::TestNoReconnectWithoutTheUser` |
| TERM-25 | An unplugged serial adapter shows "Waiting for COMn"; the same adapter (USB serial number) is reopened when back, sending nothing. | `studio/engine/internal/terminal/serial/watch_test.go::TestSameAdapterReopensWithoutSending` |
| TERM-26 | Starting the app never connects; the last tabs come back Closed. | `studio/engine/internal/terminal/session/restore_test.go::TestStartNeverConnects` |
| TERM-27 | The exit prompt lists open sessions; on exit every session closes cleanly. | `studio/tests/frontend/terminalExit.test.ts::exit prompt names open sessions` |
| TERM-30 | Input frames are numbered; the engine writes each exactly once, in order, and acknowledges; a resend never duplicates. | `studio/engine/internal/terminal/session/input_test.go::TestEachKeystrokeIsWrittenExactlyOnce` |
| TERM-31 | Input carries its connection epoch; input for an earlier epoch or a session not Connected is discarded and shown as "Not connected: not sent"; nothing is queued. | `studio/engine/internal/terminal/session/input_test.go::TestInputForAnOldConnectionIsNeverSent` |
| TERM-32 | Only the visible, focused terminal receives keys; switching tabs moves focus; there is no multi-send. | `studio/tests/frontend/terminalInput.test.ts::keys go only to the focused terminal` |
| TERM-33 | A focused terminal owns every key; app shortcuts do not fire; copy and paste are Ctrl+Shift+C and Ctrl+Shift+V. | `studio/tests/frontend/terminalInput.test.ts::app shortcuts never fire inside the terminal` |
| TERM-34 | Pasting more than one line asks first, naming the session and address and showing the lines; control characters are shown; right-click opens a menu and never pastes. | `studio/tests/frontend/terminalPaste.test.ts::multi-line paste asks first` |
| TERM-35 | Enter (CR, LF, CR LF), Backspace (^H, ^?), local echo, encoding (UTF-8, CP437, Latin-1) and paste delay are per session and produce exactly the configured bytes. | `studio/engine/internal/terminal/keys/keys_test.go::TestConfiguredKeysProduceExactBytes` |
| TERM-36 | View only: while on, no byte is sent. | `studio/engine/internal/terminal/session/input_test.go::TestViewOnlySendsNothing` |
| TERM-40 | SSH signs in by password, keyboard-interactive or key (Ed25519, ECDSA, RSA, `.ppk` import), opens a PTY with terminal type and size and sends size changes. | `studio/engine/internal/terminal/ssh/client_test.go::TestSignInMethodsAndWindowSize` |
| TERM-41 | A first SSH connection shows the fingerprint and asks; a changed key blocks with Don't connect as the default and nothing is sent; host keys are app data. | `studio/engine/internal/terminal/ssh/hostkeys_test.go::TestChangedHostKeyBlocksBeforeAnyInput` |
| TERM-42 | Old SSH algorithms are used only when the session allows them and show a "Weak encryption" chip; never by default. | `studio/engine/internal/terminal/ssh/legacy_test.go::TestOldAlgorithmsOnlyPerSession` |
| TERM-43 | Telnet negotiates ECHO, SGA, TTYPE, NAWS and BINARY, doubles byte 255 both ways, follows the Enter setting and has Active/Passive mode. | `studio/engine/internal/terminal/telnet/codec_test.go::TestByte255AndNegotiation` |
| TERM-44 | Serial sets baud, data bits, parity, stop bits, flow control and DTR/RTS on open, sends Break, lists ports with USB names and names a busy port plainly. | `studio/engine/internal/terminal/serial/port_test.go::TestLineSettingsBreakAndBusyPort` |
| TERM-45 | Raw TCP passes bytes unchanged both ways. | `studio/engine/internal/terminal/rawtcp/conn_test.go::TestBytesPassUnchanged` |
| TERM-46 | Network sessions leave from the chosen card address (ADR-0123, like the SCADA master); a missing address fails with a reason. | `studio/engine/internal/terminal/dial/dial_test.go::TestChosenCardAddressIsUsed` |
| TERM-50 | Keystrokes are written at once (no batching, no Nagle); output reaches the page in binary frames at most 16 ms apart. | `studio/engine/internal/terminal/session/latency_test.go::TestKeystrokesLeaveAtOnce` |
| TERM-51 | A credit window bounds undrawn output: network sessions pause reading, serial keeps a bounded buffer and announces "N bytes skipped"; engine memory per session is bounded. | `studio/engine/internal/terminal/session/backpressure_test.go::TestSlowPageNeverGrowsMemory` |
| TERM-52 | Terminal bytes never pass through the event bus, the push stream or runtime logs. | `studio/engine/internal/terminal/session/isolation_test.go::TestBytesStayOffTheEventBus` |
| TERM-53 | Gates: p99 added keystroke latency under 5 ms; 20 MB of output with zero loss; 20 sessions for 72 h with flat memory; IED cadence gates unchanged with 10 busy terminals. | `studio/engine/internal/terminal/bench/gates_test.go::TestTerminalGates` |
| TERM-60 | Terminal routes and the WebSocket pass the existing security order (403, 401, 402); the WebSocket also needs the one-time token from opening the tab; a cross-origin upgrade is refused. | `studio/engine/internal/api/terminalapi/ws_test.go::TestUpgradeNeedsOriginSessionLicenseAndToken` |
| TERM-61 | Logs record open, close and fail with IDs, protocol, address and reason; never keystrokes, output, passwords or keys. | `studio/engine/internal/terminal/session/logging_test.go::TestLogsHoldNoKeystrokesOrSecrets` |
| TERM-62 | Recording to a file is off by default, per session, in a folder the user picks, with a warning that recordings can contain typed passwords. | `studio/engine/internal/terminal/session/record_test.go::TestRecordingIsOptIn` |
| TERM-63 | Where `GET /api/v1/terminal/tabs` answers 404 (the frozen Python engine) the page hides the tool. | `studio/tests/frontend/terminalPlace.test.ts::tool is hidden without the terminal routes` |
| TERM-64 | Unlicensed, new sessions are refused with 402; a session already open is not cut. | `studio/engine/internal/api/terminalapi/license_test.go::TestOpenSessionsAreNotCutByTheGate` |
| TERM-65 | Development and the packaged app use the same engine code, the same bundled xterm.js and the same page policy; the dev proxy forwards the WebSocket. | `studio/tests/frontend/terminalParity.test.ts::dev proxy forwards the terminal websocket` |

## Defaults

| Setting | Default |
| --- | --- |
| Connect timeout | 10 s |
| SSH keep-alive | 30 s, lost after 3 misses |
| TCP keep-alive | 15 s |
| Terminal type | `xterm-256color` (per session: `vt100`) |
| Enter / Backspace | SSH and raw TCP CR, Telnet CR NUL, serial CR / ^? |
| Encoding | UTF-8 |
| Engine output buffer | 4 MB per session |
| Page scrollback | 10,000 lines |
| Undrawn output window | 256 KB |
| Open sessions | at most 32 |
| Auto-reconnect | off |

## Open questions

Resolved with the owner on 2026-12-15:
- Where it runs: inside the engine. Local shell: later version. Sessions: saved automatically in
  the project; the terminal works with any project. License: part of the app, no separate gate.

Still open (proposed answer in brackets, confirm before phase 2):
1. Which real devices can the owner provide for the evidence record? (OpenSSH, Dropbear, one
   managed switch, one relay with a Telnet ASCII port, FTDI and Prolific adapters.)
2. Should a session already open be cut when the trial ends? (No: never cut a live connection to
   a device mid-command; refuse new ones.)
3. Should auto-reconnect be offered at all in version 1? (Yes, per session, off by default.)

## Build status

Phase 1 (change 0251, 2026-12-15): engine core and raw TCP. These rules have their named tests
in place and passing; they stay proposed until the whole spec is promoted: TERM-11, TERM-20,
TERM-21, TERM-22, TERM-30, TERM-31, TERM-35, TERM-36, TERM-45, TERM-46, TERM-50, TERM-51,
TERM-52, TERM-60, TERM-61, TERM-64. Not yet built: the page, SSH, Telnet, serial, saving in the
project, credentials, import, recording.

Saved sessions (change 0252): TERM-10 and TERM-12 pass; secret-named keys are refused (the
Credential Manager half of TERM-13 comes with SSH).

Page (change 0253): TERM-01 to TERM-07, TERM-32 to TERM-34, TERM-63 and TERM-65 have their tests
in place and passing; the page was driven in Chromium against the composed engine and a test
device (connect, reload and resume, close and Enter to reconnect, view only, multi-line paste).
TERM-27 (exit prompt naming sessions) is not built: the packaged window's exit question is the
browser's own, which cannot list them.

SSH (change 0254): TERM-13, TERM-23 (SSH keep-alive), TERM-24, TERM-40, TERM-41 and TERM-42 have
their tests in place and passing against an in-process SSH server; the page was driven in Chromium
(host key, wrong then right password, typing). Not built: `.ppk` keys (TERM-40 says import; users
export them with PuTTYgen until the PuTTY import of TERM-15), agent, forwarding. Not yet run
against real devices or on Windows.

Telnet (change 0255): TERM-43 has its named test in place and passing (codec tables from the RFCs,
a real socket and the engine's WebSocket); TERM-23's Telnet NOP is a per-session option, off by
default; local echo "auto" follows the device's ECHO option. The Telnet decoder and the page-frame
decoder were fuzzed 10 minutes each. Not yet run against a real device or on Windows; PuTTY's
local line editing is not built.

Serial (change 0256): TERM-25 and TERM-44 have their named tests in place and passing (a fake
port for every setting, Break, the busy port and the adapter back under another COM name; the
real library on a Linux pseudo-terminal for bytes and line). The unplugged state is called
Waiting. Flow control is none or XON/XOFF; RTS/CTS is not offered, since the port library cannot
set it. Not yet run with a real adapter or on Windows.

## Reserved rule IDs

| Prefix | Rules |
| --- | --- |
| `TERM` | 01-07 layout and identity; 10-15 saving and import; 20-27 stability; 30-36 input safety; 40-46 protocols; 50-53 speed; 60-65 trust, license and parity |
