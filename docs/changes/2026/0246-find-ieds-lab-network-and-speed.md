# 0246 Find IEDs finds the ScadaBench Lab IEDs again, and scans four times faster

Date: 2026-11-26. Owner: "why now the IED explorer can't find the IEDs on the scadabench lab
network? it used to find them, and how to make it faster search and accurate? faster"; then "not
allowed to stress cpu or ram". Amends [ADR-0152](../../decisions/ADR-0152-find-ieds-automatic-and-range.md)
(section "Amendment"). Layers: Go engine (`tools/scan`), docs. No frontend change.

## Cause

Measured on the owner's PC (`/tools/scan/networks`): the ScadaBench Lab card lists 13 addresses,
each a /32 (one per running simulated IED). Change 0244 treated the card as virtual (off until
Include) and skipped this PC's own address on every network, so each Lab network had 0 addresses:
with Include on, "Networks: 15 · 4,347 addresses" still never probed a Lab IED.

## Change

- `lab_network.go`: the Lab card is one automatic network of exactly its usable addresses
  ("13 IED addresses"), probed from the address Windows chooses; down when the card is down.
- `cards.go`: this PC's own address is probed too (a /24 counts 254, a /20 4094).
- `live_run.go`: Automatic and Specific range probe 256 at a time with the same 500 ms wait; a
  device is listed in address order as it answers and identified at once (one `studio_live`,
  started at the first answer); progress pushes at most every 250 ms, a found device at once.
  The classic scan (`run.go`, Python parity) is unchanged.
- `neighbours*.go`: This PC's and the Lab card's IED addresses and the addresses in Windows'
  neighbour table (`GetIpNetTable`, dynamic/static entries, read at each scan) are probed first.

## Evidence

- Go: `scan` tests (Lab card, own address, neighbours first, first hosts, identify per card in any
  order), `toolsapi`, all `tools/...` packages pass.
- Test copy of this build (port 8962, empty data folder, sample IED, this PC, Wi-Fi /20 + This PC):
  - before: 4,347 addresses in 32.7 s (change 0244); now 4,348 in 8.1-8.4 s;
  - the IED on This PC listed at 0.09 s and identified at 0.42 s (was 7.8 s, after the sweep);
  - engine during the scan: CPU at most 1.6 % of the PC, working set 33 -> 48 MB, back after.

## Limitations

- At the time of the test the owner's station was stopped, so the Lab card had no IED addresses:
  the Lab path is covered by tests on the measured card shape, not by a live Lab scan.
- The 0.1.38 installer built earlier today does not contain this fix; it needs a rebuild.
- More probes at once means more ARP requests per second on a site LAN (about 500/s while a /20
  is swept); the wait per address is unchanged.
