# 0256 Terminal serial

Date: 2026-12-15. Owner: "Do all bro i need to close" (serial is next in the plan). Phase 3 of
[testing/terminal-plan.md](../../testing/terminal-plan.md), decision
[ADR-0154](../../decisions/ADR-0154-terminal-tool.md), which already names `go.bug.st/serial`.
Layers: Go engine (new `terminal/serial`; the Waiting state in `terminal/session`; serial fields in
`terminal/saved`; waiters in `terminal/manager`; `GET /terminal/ports`; the serial dialer in
`app/wire_terminal.go`), dependency (`go.bug.st/serial` v1.6.4 with its licence), page (port and
line in the session dialog, Waiting state), docs.

## Change

- **Dependency**: `go.bug.st/serial` v1.6.4 (BSD-3-Clause), as ADR-0154 decided, with
  `github.com/creack/goselect` v0.1.2 (Unix only, not linked into the Windows engine). Licence in
  `studio/packaging/third_party/go-licenses/bug-st-serial/`, copied by the release steps.
- **Line** (TERM-44, `serial/port.go`): baud (50 to 4,000,000, 9600 default), data bits 5 to 8,
  parity none/odd/even/mark/space, stop bits 1/1.5/2, DTR and RTS on or off, all set when the
  port opens. Break holds the line 400 ms. A port that another program holds is named plainly
  ("COM3 is in use by another program"); a missing one, refused access and settings the adapter
  refuses each have their own words.
- **Flow control**: none (default) or XON/XOFF, done by ScadaBench: XOFF from the device holds
  typing (sent in 64-byte pieces) until XON, and both bytes are taken out of the output. RTS/CTS
  is not offered: the library has no setting for it and always turns it off.
- **Port list** (`GET /api/v1/terminal/ports`): each port with its USB name, VID, PID and serial
  number, in number order (COM2 before COM10). The session keeps the adapter's serial number
  (`usb_serial`) next to the port name.
- **Unplug and same adapter** (TERM-25, `serial/watch.go`, `session/waiting.go`): a port that
  stops answering puts the tab in a new state, Waiting ("Waiting for COM3 (cable unplugged)"),
  with words, the ⧖ symbol and a thick dotted border. The engine looks at the port list every
  second; the same adapter, found by its USB serial number even under another COM name, or else
  the same port name, is opened again without sending anything. "Stop waiting" ends it;
  Reconnect stops the wait and opens at once.
- **Output** keeps flowing when the page is slow: a serial port cannot be paused, so the session
  reads into its ring and names any skipped bytes (TERM-51).
- **Saved sessions**: serial sessions store `serial_port`, `usb_serial`, `baud`, `data_bits`,
  `parity`, `stop_bits`, `flow`, `dtr`, `rts`, and no host fields; shown as "COM3 · 9600 8N1".
- **Page**: in New session, Serial shows the port (this PC's list, with Look for ports again, or
  typed), the adapter's name and whether it can be found by its serial number, then speed and the
  line choices; host, port and Connect from are hidden. Serial is now offered.

## Evidence

- Go, with `-race`: `serial` TestLineSettingsBreakAndBusyPort, TestXonXoffHoldsWriting,
  TestSameAdapterReopensWithoutSending (the adapter comes back as COM5),
  TestAnAdapterWithoutSerialNumberIsFoundByName, and TestRealPortOnAPseudoTerminal: the real
  library on a Linux pseudo-terminal pair, with the baud, stop bits and odd parity read back from
  the port, all 256 byte values both ways, and the far end closing seen as the adapter gone.
  `session` TestAnUnpluggedDeviceIsWaitedFor, TestDisconnectOrConnectWhileWaiting; `saved`
  TestSerialLineDefaultsAndLabel; `manager` TestSerialTabsGetTheirWaiter; `terminalapi`
  TestPortsAreListedWithTheirUSBNames. Windows `go vet` and `go build ./...` pass;
  `go mod verify` passes.
- Node: `terminalSerial.test.ts` (the page's choices and limits read from the engine's source,
  the line label, the dialog, Waiting), the updated state test, the whole frontend suite; `tsc`;
  `vite build`.
- Chromium against the composed engine: Serial in New session hides host, port and Connect from,
  focuses the port, lists this machine's port, says a typed name not in the list is opened by
  name; COM3 at 115200 8E1 saved as "COM3 · 115200 8E1", the tab showed "⧖ Waiting" with
  "Waiting for COM3 (not on this PC)" and Stop waiting, which ended it as "Disconnected by you".
  The first symbol tried, ◐, drew too small in the fallback font and was replaced.

## Limitations

- Not run with a real adapter or on Windows: FTDI, Prolific and CH340 on the owner's PC remain
  (plan phase 3), including what Windows reports for a pulled adapter.
- A pseudo-terminal always reads back 8 data bits and no parity, so those two settings are
  checked through the library's mode in the fake-port test only.
- CH340 and many Prolific adapters have no USB serial number; they are found again by port name
  only, and the dialog says so.
- RTS/CTS hardware flow control is not offered; local line editing is not built.
