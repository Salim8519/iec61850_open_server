# 0255 Terminal Telnet

Date: 2026-12-15. Owner: "Do all bro i need to close" (Telnet is next in the plan). Phase 3 of
[testing/terminal-plan.md](../../testing/terminal-plan.md), decision
[ADR-0154](../../decisions/ADR-0154-terminal-tool.md) (own codec, no new dependency). Layers: Go
engine (new `terminal/telnet`; device-following echo in `terminal/session`; Telnet fields in
`terminal/saved`; the Telnet dialer in `app/wire_terminal.go`), page (Telnet start and keep-alive
in the session dialog), docs.

## Change

- **Telnet codec** (`internal/terminal/telnet/codec.go`, `options.go`): RFC 854 commands and NVT,
  option negotiation (RFC 855) with RFC 1143's states, so an option already in a state is never
  answered again and two ends cannot loop. ScadaBench asks WILL NAWS, WILL TTYPE, DO ECHO, WILL SGA
  and DO SGA (PuTTY's opening requests without NEW-ENVIRON), accepts BINARY both ways and refuses
  every other option. TTYPE SEND is answered with the session's terminal type (RFC 1091); NAWS
  (RFC 1073) is sent on agreement and on every resize. A subnegotiation longer than 256 bytes is
  read to its end and ignored; IAC with a command inside one ends it.
- **Bytes** (TERM-43): byte 255 is doubled both ways, inside NAWS too. A CR typed alone goes as
  CR NUL while ScadaBench is not binary (RFC 854), CR LF stays CR LF and LF stays LF, so the
  session's Enter setting decides; CR NUL from the device is shown as CR. In BINARY mode CR goes
  alone and NUL is data. Break is IAC BRK.
- **Active and Passive start**: Active (default) sends the requests at once; Passive waits for the
  device's first negotiation, as PuTTY's Passive mode does (`telnet_mode`).
- **Keep-alive** (TERM-23): IAC NOP every `keepalive_s` seconds, 0 (default) for none, at most 3600;
  TCP keep-alive stays on every socket.
- **Connection** (`conn.go`): reading never waits for a write. Answers to the device and NOPs are
  written by their own goroutine, so a device that stops reading cannot stop its output from
  being read; a failed background write closes the link and names the write's error.
- **Local echo "auto"** follows the device: on while the device has not agreed to ECHO, off once
  it has (a password prompt after WILL ECHO is not shown). `session.DeviceEcho` and
  `Spec.EchoFollowsDevice`; raw TCP and SSH keep their rule.
- **Page**: Telnet start (Active, Passive) and keep-alive seconds under Terminal settings, shown
  for Telnet only; on Telnet the usual Enter reads "CR NUL (usual)", as it is sent. Telnet is now
  offered in New session.
- **Fuzz**: the existing page-frame fuzzer now also checks what it accepts.

## Evidence

- Go, with `-race`: `telnet` TestByte255AndNegotiation, TestEveryRequestAndRefusal (16 requests),
  TestAnswersToOurRequests, TestPassiveWaitsForTheDevice, TestSplitAcrossReads (every cut),
  TestLongAndBrokenSubnegotiation, TestActiveStartResizeAndBreak, TestPassiveStartWaits,
  TestKeepAliveSendsNOP, TestReadEndsWhenTheDeviceCloses (real sockets); `session`
  TestLocalEchoFollowsTheDevice; `saved` TestTelnetStartAndKeepAlive; `terminalapi`
  TestTelnetEchoFollowsTheDevice through the routes and the WebSocket (local echo before WILL
  ECHO, none for the password after it, Enter as CR NUL, opening requests first). Windows `go vet`
  and `go build ./...` pass.
- Fuzz, 10 minutes each, no failure: the Telnet decoder (`FuzzDecode`, whole and split at any
  point) ran 26.2 million inputs, 113 in its corpus; the page-frame decoder 17.0 million, 378.
- Node: `terminalTelnet.test.ts` and the whole frontend suite; `tsc`; `vite build`.
- Chromium against the composed engine and a Telnet test device that negotiates like a switch:
  Telnet session saved and connected, login echoed once by the device, password not shown, the
  device saw terminal type `xterm-256color` and the real window size (127x41), Send Break shown.

## Limitations

- Not run against a real relay, switch or terminal server, nor on Windows; no byte comparison
  with PuTTY yet (phase 6).
- PuTTY's local line editing is not built; urgent data (Synch, DM) is not read; NEW-ENVIRON,
  LINEMODE and Telnet over TLS are not offered.
