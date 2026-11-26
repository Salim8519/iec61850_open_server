# 0244 Find IEDs: Automatic or Specific range, from the right network card

Date: 2026-11-26. Owner, for 0.1.38: "Make it autonomous or specific range"; "Must test and must send
screenshots". Decision [ADR-0152](../../decisions/ADR-0152-find-ieds-automatic-and-range.md).
Layers: Go engine (`tools/scan`, `tools/explorer`, `tools/memory`, `api/toolsapi`, `app`),
frontend (`features/tools/find`, `features/tools/explorer`, `ui/PanelPopover`), docs.

## Change

- Go `scan`: `Networks` (every network of a card, /20 at most, physical cards by default, This PC),
  `PlanTargets` (address, range, network up to /20, comma list, 4096 max), `LocalFor` and
  `HasUsableAddress` (which card address a probe goes out from), `StartGroups` with `new_only`,
  `PortOpenFrom` (TCP connect from the card address), an ordered worker pool so the nearby /24 goes
  first. Classic routes and status unchanged.
- Go routes `/tools/scan/networks|auto|plan|range|include|mode`; IED Explorer connect accepts
  `card`; commands and identify carry `local`; a failed connection through a card says the card
  may not reach the address. Memory keeps the new omittable keys.
- Frontend: Automatic / Specific range in one toolbar row; the networks open from a
  "Networks: N · M addresses" button as a narrow list with Include; results table with a
  Network column and Full view; IED Explorer "Go out from". New shared `PanelPopover`.
- After the owner's review of the first layout ("network selection taking huge vertical space",
  no full mode): the tall networks panel became the toolbar button and pop-up, the per-network
  section rows became a column, and Full view was added. Then ("the list is cut off ... ugly and
  big"): the wide table pop-up became a 400 px list, one line per card, network lines only under
  checked cards, short words ("Checking 26%", "1 found · just now"), no paragraph.
- The new routes are declared Go-only (`toolsapi.FindRoutes`) for the Flask route parity test.

## Evidence

- `verify.py` PASS (including the Flask route parity with `STUDIO_PYTHON`).
- Go tests: `scan` (networks, /20 narrowing, host order, list parsing, card address, groups,
  new-only, a real listener reached from 127.65.0.41, nearby-first order 5 runs), `toolsapi` (plan,
  refusals, range scan remembered), `explorer` (commands carry local; real `studio_ied` reached
  through 127.0.0.1 and refused from 203.0.113.9), `memory`. Frontend tests and tsc.
- Browser, test copy of this build at 1366x768 (screenshots sent to the owner):
  - Automatic on open: 4,347 addresses in 2 networks (Wi-Fi /20, This PC) in 32.7 s; the This PC
    IED found, with its Network column; probes from the Wi-Fi address 172.20.9.238.
  - Networks list: 406 px wide at 1366x768, no inner scroll or clipping (measured); Include on
    VMnet8 added its line and scanned only its 253 addresses while the others kept their result.
  - Specific range: one row, "Will check 1 address. Windows chooses the card.", found in 0.4 s.
  - Full view shows only the results; Esc goes back.
  - IED Explorer card list: unplugged cards and ScadaBench Lab (no usable address) cannot be
    chosen; Open in Explorer connected; through VMnet8 a loopback IED is refused, as expected.

## Limitations

- Plugging a card in was not done physically; the "new networks only" path was exercised through
  Include. No real IED on a station network was scanned in this change.
- Under the Python engine only the classic scan exists.
