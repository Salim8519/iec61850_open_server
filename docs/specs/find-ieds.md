# Spec: Find IEDs

Decision: [ADR-0054](../decisions/ADR-0054-tools-place.md).
Change: [0081](../changes/2026/0081-ied-explorer-find-ieds.md), [0244](../changes/2026/0244-find-ieds-automatic-and-range.md)
([ADR-0152](../decisions/ADR-0152-find-ieds-automatic-and-range.md)).

## Purpose

Answer "what IEC 61850 devices are on this network?" in one press, with vendor, model and
firmware, so a beginner knows where to connect.

## Behaviour contract

- **Choose and Search (Go engine, change 0248).** The Network card list holds every network of
  every card (at most a /20 each, the /24 around the card first), the ScadaBench Lab card (its
  running IEDs, or "no IEDs running (press Run)") and This PC (127.50.0.0/24), then "Type
  addresses…". Nothing is scanned until Search. The engine picks the first choice (the last one
  used, else the Lab while IEDs run, else Ethernet, Wi-Fi, This PC) and reads the cards from
  Windows when Search is pressed; an unplugged card or a stopped Lab is refused in words. This
  PC's own addresses are probed too (an IED may listen on them).
- **Speed (Go engine, change 0246).** 256 probes in flight with the same wait per address; the
  simulated IEDs on this PC and Windows' known neighbours first; a device is listed the moment it
  answers and identified straight away; progress reaches the page at most four times a second.
- **Type addresses (Go engine).** One address, a range such as `a.b.c.20-40`, a network up to a
  /20 or a comma list, at most 4096 addresses, from the card chosen in "Go out from" (or Windows
  chooses). The page states what will be checked and from which card address before Find IEDs
  is pressed. The choice, list, card and port are remembered.
- **Card.** Probes, identify and Open in Explorer go out from the card's own address.
- **Classic (Python engine).** A /24 or smaller network, one address or a range, as before.
- **Probe.** Port 102 (or the chosen port) is opened with bounded parallelism and a short
  timeout, using plain sockets. Progress is shown and the scan can be stopped.
- **Identify.** Each open port is asked for its MMS identity (vendor, model, revision) and its
  logical devices through the read-only `identify` operation. A device that refuses is
  listed with the reason.
- **Results.** Answer times, identity, the card and network, and an "Open in Explorer" button;
  Full view shows only the results (ADR-0095).
- **Layout (ADR-0064).** The form is one toolbar row: Network card, Port, the typed-address fields when chosen, Search and a "?";
  a thin progress line sits under it and the results fill the window, filtered by search,
  Answered, IEC 61850 only, Not in project and vendor ([tool layout](tool-layout.md)).
- **Safety.** No writes and no other ports. Only the previewed range is scanned.

| ID | Rule | Enforced by |
| --- | --- | --- |
| FIND-01 | Ranges are limited to 256 addresses and explained before scanning. | `studio/tests/unit/test_explorer_find.py::test_scan_range_is_limited_and_explained` |
| FIND-02 | Every network of every card is listed (a /20 at most, own /24 first) plus the Lab IEDs and this PC; an unplugged card or a stopped Lab is listed and refused at Search in words. | `studio/engine/internal/tools/scan/cards_test.go::TestNetworksScanPhysicalCardsAndEveryNetworkOfACard`, `studio/engine/internal/tools/scan/cards_test.go::TestHostsStartNearThisPC`, `studio/engine/internal/tools/scan/groups_test.go::TestNearbyAddressesAreProbedFirst`, `studio/engine/internal/api/toolsapi/find_routes_test.go::TestFindRoutesListEveryNetworkAndSearchTheChosenOne` |
| FIND-06 | Specific range reads a list of up to 4096 addresses and refuses wider input in words. | `studio/engine/internal/tools/scan/cards_test.go::TestPlanTargetsReadsListsUpToAFullSlash20`, `studio/engine/internal/api/toolsapi/find_routes_test.go::TestFindRoutesListEveryNetworkAndSearchTheChosenOne` |
| FIND-07 | Probes, identify and IED Explorer go out from the chosen card's address; unusable cards are refused. | `studio/engine/internal/tools/scan/groups_test.go::TestPortOpenFromUsesTheCardAddress`, `studio/engine/internal/tools/scan/cards_test.go::TestLocalForPicksTheCardAddressOnTheTargetNetwork`, `studio/engine/internal/tools/explorer/local_test.go::TestConnectThroughACardAddressOnARealServer`, `studio/engine/internal/tools/explorer/local_test.go::TestCommandsGoOutFromTheConnectedCard` |
| FIND-08 | Search scans only the chosen network, remembers it and the port; classic scans report no groups. | `studio/engine/internal/api/toolsapi/find_routes_test.go::TestFindRoutesListEveryNetworkAndSearchTheChosenOne`, `studio/engine/internal/tools/scan/groups_test.go::TestClassicScanStatusHasNoGroups`, `studio/engine/internal/api/toolsapi/find_routes_test.go::TestFindRoutesScanARangeThroughACard` |
| FIND-10 | The Lab card lists its running IEDs as one network; this PC's IEDs and known neighbours are probed first. | `studio/engine/internal/tools/scan/cards_test.go::TestLabCardScansItsIedAddresses`, `studio/engine/internal/tools/scan/cards_test.go::TestNeighboursAreProbedFirst` |
| FIND-11 | A device is listed and identified as it answers, from its own card. | `studio/engine/internal/tools/scan/groups_test.go::TestAutomaticScanProbesEachNetworkFromItsCard` |
| FIND-09 | Nothing scans by itself: a scan starts only from Search with the chosen network; the engine picks the first choice; the results have Full view. | `studio/tests/frontend/tools.test.ts::find IEDs: choose a network card and press Search; nothing scans by itself` |
| FIND-03 | Open ports are found and identified; a scan can be stopped and needs the live client. | `studio/tests/unit/test_explorer_find.py::test_scan_finds_open_ports_and_identifies_them`, `studio/tests/unit/test_explorer_find.py::test_scan_needs_the_live_client_and_can_be_stopped` |
| FIND-04 | Identify reports identity and devices, or a reason. | `studio/tests/protocol/test_explorer_wire.py::test_identify_reports_identity_and_devices`, `studio/tests/protocol/test_explorer_wire.py::test_identify_unreachable_port_gives_a_reason` |
| FIND-05 | A real scan finds and identifies a stand-in IED end to end. | `studio/tests/protocol/test_explorer_wire.py::test_find_ieds_scans_a_range_and_identifies_the_stand_in`, `studio/tests/integration/test_tools_api.py::test_explorer_and_find_ieds_over_http` |
