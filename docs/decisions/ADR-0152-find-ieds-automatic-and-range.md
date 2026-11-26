# ADR-0152: Find IEDs Automatic and Specific range, scans bound to a network card

Accepted: 2026-11-26. Owner, 2026-11-26, for 0.1.38: "Fix the find ied explorer. Make it autonomous
or specific range"; ideas approved with "Must test and must send screenshots". Then: the networks
list took "huge vertical space" and the results had no full mode "just like the other tables".
Change [0244](../changes/2026/0244-find-ieds-automatic-and-range.md). Spec
[Find IEDs](../specs/find-ieds.md). Amends the Find IEDs part of change 0237.

## Problem

Find IEDs scanned one /24 the user picked from chips (change 0237). A station network wider than a
/24, a second network on the same card, or a card plugged in later was missed unless the user knew
to pick it. Probes left from whatever card Windows chose, so on a PC with several cards on
overlapping networks the scan and IED Explorer could talk through the wrong card.

## Decision

1. **Two modes, Go-only.** New routes under `/tools/scan/`: `networks` (the plan), `auto`, `plan`,
   `range`, `include`, `mode`. The classic `/tools/scan/preview` and `/start` keep their Python
   byte parity (256 limit, no groups); the new modes report `mode` and `groups` only when used.
2. **Automatic (default)** scans by itself when the tool opens: every network of every connected
   Ethernet and Wi-Fi card, plus This PC (127.50.0.0/24). Networks wider than a /20 are narrowed to
   the /20 around the card's address, with a note. The /24 around the card is probed first. Virtual
   and VPN cards are listed but scanned only after Include (remembered per card); unplugged cards
   are listed as not connected. Every 5 s the plan is read again; a changed set of networks scans
   only the new ones (`new_only`), keeping earlier results.
3. **Specific range**: one address, a range, a network up to a /20, or a comma list, at most 4096
   addresses, and the card to go out from ("Windows chooses the card" or a connected card with a
   usable address; others are listed but cannot be chosen, with the reason). The engine answers
   how many addresses and which card address before anything is probed.
4. **Card binding.** Each probe connects from the card's own address (`net.Dialer.LocalAddr`);
   identify and IED Explorer pass that address as `local` to `studio_live` / `studio_control`
   (`IedConnection_setLocalAddress`, change 0233). "Open in Explorer" carries the card; IED
   Explorer has a "Go out from" choice, remembered as the Go-only memory key `explorer.card`.
5. **Display.** One toolbar row: mode, port, then either a "Networks: N · M addresses" button
   that opens a narrow list (one line per card, one per checked network with its status,
   Include on virtual cards) or the range fields.
   Results are one table with a Network column and Full view (ADR-0095), list key `findResults`.
   The shared `PanelPopover` control is a toolbar button that opens a panel placed like Menu.
6. **Memory.** `find.mode`, `find.specific`, `find.card`, `find.include` and `explorer.card` are
   omittable Go-only keys; memory written by the Python engine is unchanged.

## Compatibility

Additive. Python keeps the classic routes and memory bytes. No native or wire change: probes are
TCP connects to the chosen port and the read-only `identify`, as before. Probing 64 at a time with
a 500 ms timeout gives about 128 addresses a second, so a full /20 takes about 32 s.

## Rejected

- Scanning every card including virtual and VPN by default: they reach other people's networks.
- No limit on network size: a /16 is 65,534 addresses (over 8 minutes) and impolite on a site LAN.
- A tall networks panel above the results (first try), then a wide table pop-up (second): both
  too big; replaced by the narrow list.

## Amendment (change 0246, 2026-11-26)

Owner: IED Explorer "can't find the IEDs on the ScadaBench Lab network ... it used to find them",
make it faster and accurate, and do not stress CPU or RAM.

- The Lab card (`virtual_lab`) holds one /32 per simulated IED, so as a virtual card it was off and,
  even with Include, each network had 0 addresses (this PC's own address was skipped). It is now
  scanned by itself as one network of exactly its addresses. This PC's own address is probed on
  every network: a port nobody listens on answers at once.
- Go-only scans probe 256 addresses at a time with the same 500 ms wait (a /20 in about 8 s
  instead of 32 s); the classic scan is unchanged. This PC's and the Lab card's IEDs and the
  addresses in Windows' neighbour table (read fresh, nothing sent) go first. A device is listed in
  address order the moment it answers and identified at once through one studio_live, started
  only when a device answers. Progress pushes are limited to four a second.

## Amendment 2 (change 0248, 2026-11-26)

Owner: "never do something without asking me"; "just make user select any interface and click
search". The Automatic mode (point 2), Include and new-network scans are withdrawn. Find IEDs lists
every network of every card, the ScadaBench Lab IEDs and This PC, plus "Type addresses…"; nothing
is scanned until Search, which reads the cards from Windows at that moment. The engine picks the
first choice. Card binding, typed addresses, speed (amendment 1) and the classic scan are unchanged.

