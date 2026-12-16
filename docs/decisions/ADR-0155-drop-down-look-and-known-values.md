# ADR-0155: Drop-down lists look picked, not typed; terminal fields list their known values

Accepted: 2026-12-16. Owner, 2026-12-16: "highlight the drop-down list a bit better, a bit", "add
more values so user don't have to fill … there are known values like serial speeds", "writing
'usual' … was so noob", "keep default settings, don't headache or risk user". Change
[0257](../changes/2026/0257-drop-downs-and-known-values.md). Amends the field rules of
[interactions.md](../design/interactions.md) (Raised panels, ADR-0147).

## Problem

A drop-down looked exactly like a text box: white fill, the same border, only the small system
arrow. In the terminal's New session, fields with well-known values (serial speed, port, terminal
type, keep-alive, the card to connect from) had to be typed, and several choices carried the word
"(usual)".

## Decision

1. **Every drop-down in the app** (`select`, `styles/base.css`) is a raised control to pick from:
   light blue fill `--select-fill` (#eaf1fc), `--shadow-raise`, the hand cursor; on hover the
   border turns accent blue and the fill `--select-fill-hover` (#dde8fa). The system arrow, sizes,
   padding and font are unchanged, so no drop-down anywhere grows, shrinks or clips. A disabled
   drop-down keeps the locked look of ADR-0094 (flat, dotted, grey). Text boxes stay white.
2. **Known values as lists** in Terminal › New session, each opening on the value the engine
   already uses when nothing is chosen, with **Custom…** showing a box for any other value:
   speed 300 to 921600 (9600), port per protocol (SSH 22, 2222; Telnet 23, 2001, 4001, 10001; raw
   TCP 2001, 4001, 10001, 23, with no default so its box shows), terminal type (xterm-256color,
   xterm, vt100, vt220, ansi, linux), Telnet keep-alive (Off, 30 s, 1, 2, 5 min) and Connect from
   (Automatic, then this PC's IPv4 addresses from `GET /network/adapters`, leaving out simulated-IED
   and link-local addresses). A saved value not in a list is shown in the box, unchanged.
3. **No "(usual)"**: the default is simply the value already chosen, as PuTTY and MobaXterm do.

## Compatibility

Look only: no route, saved field, default or engine behaviour changes. The protocol's own port is
still stored as empty (the engine fills it), so changing the protocol follows its port. The
adapter list is the existing route Network setup uses (cached 10 s); when it cannot be read,
Automatic and Custom… remain.
