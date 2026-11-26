# 0248 Find IEDs: choose a network card and press Search; nothing scans by itself

Date: 2026-11-26. Owner, after the installed 0.1.38 scanned on open and missed the running Lab
IEDs: "never do something without asking me"; "just make user select any interface and click
search". Replaces the Automatic mode of [ADR-0152](../../decisions/ADR-0152-find-ieds-automatic-and-range.md)
(see its second amendment). Layers: Go engine (`tools/scan`, `tools/memory`, `api/toolsapi`),
frontend (`features/tools/find`, `api/find.ts`, `copy/find.ts`; `ui/PanelPopover` removed), docs.

## Cause

- Automatic started a scan when the page opened, which the owner never asked for.
- The networks list came from the 10 s adapter list, so a station started while Find IEDs was
  open still showed "No IEDs running" and was not scanned.

## Change

- Toolbar: Network card (every network of every card, the Lab's running IEDs, This PC, then
  "Type addresses…"), Port, Search / Stop, "?". No mode switch, no Include, no pop-up.
- `POST /tools/scan/network {network, port}`: reads the cards from Windows now, scans only that
  network, refuses an unplugged card or a stopped Lab in words, remembers `find.network` and port.
- The engine picks the first choice (`scan.Choose`): the last network, else the Lab while IEDs
  run, else Ethernet, Wi-Fi, This PC. The Lab key no longer changes with the IED set.
- Removed: `/tools/scan/auto|include|mode`, new-only scans, the included-cards memory, the
  automatic signature, `AutoNetworks` and `PanelPopover`.

## Evidence

- Go: `scan`, `memory`, `toolsapi` (list, unplugged and vanished networks refused in words, This
  PC searched, choice and port remembered and chosen next time), `app`, all `tools/...` pass.
- Frontend 530/530 (the new test refuses any automatic call), tsc clean, `check_specs` PASS.
- Test copy at 1280x800 with the owner's station running (14 IEDs on the Lab card): opening Find
  IEDs started nothing (state idle) and chose "ScadaBench Lab · 14 IEDs running"; pressing Search
  found all 14 at 0.2 s and identified all 14 as IEC 61850 by 3.4 s. The network list sizes to
  its longest entry (410 px), no clipping, the row fits.

## Limitations

- The words of the list follow the 10 s adapter list; Search itself always reads the cards now.
