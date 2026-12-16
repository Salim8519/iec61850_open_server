# 0257 Drop-down look and known values in New session

Date: 2026-12-16. Owner: "highlight the drop-down list a bit better, a bit", "there are known values
like serial speeds", "writing 'usual' … was so noob", "keep default settings, don't headache or
risk user", then "Build and push to master". Decision
[ADR-0155](../../decisions/ADR-0155-drop-down-look-and-known-values.md). Layer: page only (shared
styles, Terminal New session), docs.

## Change

- **Drop-downs, whole app** (`styles/base.css`, `styles/tokens.css`): light blue fill, raised edge,
  hand cursor, accent border on hover; the system arrow, sizes and padding stay, so nothing
  moves or clips; disabled drop-downs keep the locked grey look.
- **Known values** (`ChoiceField.tsx`, `SessionDialog.tsx`, `SerialFields.tsx`): speed, port,
  terminal type, Telnet keep-alive and Connect from are lists opening on the engine's default
  (9600, the protocol's port, xterm-256color, Off, Automatic), with Custom… opening a box for any
  other value. Raw TCP has no standard port, so its box shows at once. Connect from lists this
  PC's IPv4 addresses (`useCards.ts`, the existing `GET /network/adapters`), not simulated-IED or
  link-local ones. A saved value outside a list is shown in the box.
- **No "(usual)"** on any choice (Flow control, DTR, RTS, Enter, Backspace, Telnet start).
- **Fixes**: the Name hint read ":22" before an address was typed; a note under one field
  stretched the other fields of its row; list fields in a box now use the label's text size.

## Evidence

- Node: `terminalChoices.test.ts` (no "(usual)", ports per protocol and the protocol's port stored
  as empty, defaults, card list filtering, Custom…, the shared drop-down rule and its order before
  the disabled rule), updated `terminalSerial` and `terminalTelnet` tests; whole suite 567 pass;
  `tsc`; `vite build`.
- Chromium against the composed engine: SSH opens on port 22 with 22, 2222, Custom…; Telnet
  switches to 23; raw TCP shows its port box and hides it when 4001 is picked; Terminal settings
  open on Automatic, xterm-256color, CR NUL, DEL, Active, Off; Speed opens on 9600 and Custom…
  250000 was saved and listed as "COM7 · 250000 8N1"; Find IEDs shows its network card list in
  the new look at the same size.

## Limitations

- Connect from was seen with Automatic only: the Linux preview has no Windows adapter list; the
  card list is covered by the test and needs a look on Windows.
- The system arrow is kept on purpose (owner: no risk); a custom arrow would need per-control
  padding checks across the app's tighter drop-downs.
