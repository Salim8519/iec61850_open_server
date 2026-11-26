# 0247 Device header stays put in every role; Find IEDs lists the Lab card while stopped

Date: 2026-11-26. Owner, with screenshots of E04_BCU in Simulate and Monitor real device: "the
layout tabs navigation changes buttons position why, delete and reimport changes why"; and Find
IEDs "does not include scadabench, why". Layers: frontend (`features/devices`, `ui`,
`features/tools/find`), Go engine (`tools/scan`), docs.

## Cause

- The button left of the role switch reads "Run this IED" (Simulate), "Connect" (Monitor) or is
  absent (Skip). Its width changed the header row, so Re-import CID and Delete wrapped to a second
  line in one role and not in another. The chosen role word is bold, so the switch itself also
  changed width by a few pixels. The role line under the header was one line in Simulate and a
  wrapping paragraph in Monitor real device, so the tabs moved down.
- Find IEDs left the ScadaBench Lab card out while the station is stopped (no IED addresses), and
  its key did not change when IEDs started, so a later Run was not scanned by itself.

## Change

- `RunThisIed` `steady` (header only): the label sits over the hidden longest label, so the button
  has one width for every role and state; Skip keeps the place empty.
- `SegmentedControl`: each word reserves the width of its bold form (shared control, every use).
- `DeviceDetail`: the run button, role switch, Re-import CID and Delete are one `.detail-actions`
  group: beside the name when they fit, else together on the next row, right-aligned. (The first
  build of this change let each item wrap alone; at the owner's screen, about 1,280 px wide after
  Windows scaling, the switch dropped to its own row and the button went to the far right.)
- `RoleLine`: every role is one line; Monitor real device shows the device address with the
  sentence behind "?", Skip says "not started when you press Run" with the sentence behind "?".
- Find IEDs: the Lab card is always listed; stopped it says "No IEDs running · press Run"
  (state `empty`); its key carries a hash of the IED addresses, so starting the station is a new
  network that Automatic scans by itself (within the 10 s adapter list refresh).

## Evidence

- Browser, test copy (port 8962, sample IED), Simulate -> Monitor real device -> Skip -> Simulate:
  at 1700x900 the run button, the switch, Re-import CID, Delete and the tabs keep the same pixel
  position and size in every role (before: header 63 -> taller, button 3-4 px shifts, tabs 2 px);
  at 1366x768 the same. After the group fix, with E04_BCU (31,146 points): at 1100, 1280, 1366 and
  1700 wide the run button, switch, Re-import CID, Delete and the tabs keep the same pixel position
  in all three roles (actions on the second row).
- `/tools/scan/networks` on the owner's PC with the station stopped: "ScadaBench Lab · empty · No
  IEDs running on the lab network: press Run". Go `scan` tests (empty card listed and not scanned,
  a changed IED set is a new key); frontend 530/530; tsc clean.

## Limitations

- A live Lab scan with the owner's station running was not done in this change.
