# 0243 Re-import CID moves to the device header, beside Delete

Date: 2026-11-26. Owner, for 0.1.38: bring the Re-import CID button, which was in the Files tab, "to be
on top where delete button device is". Builds on [0240](0240-reimport-cid.md) and
[ADR-0150](../../decisions/ADR-0150-reimport-cid.md); behaviour unchanged. Layer: frontend
(`features/devices`), docs.

## Change

- `ReimportIed.tsx`: the Re-import CID button and its dialog, like `DeleteIed`.
- Device header: Re-import CID and Delete sit in one group (`detail-head-files`), so they stay side
  by side and right-aligned when the row wraps; disabled while running with "Stop the run to
  re-import".
- Files tab: the "Newer file of this IED" row is gone (Original file, Edited copy, Remove stay).
- Spec `reimport-cid.md` names the new place; release notes 0.1.38 get one "Changed:" line (the
  0.1.37 line is history and stays).

## Evidence

- `tsc` clean; frontend tests pass.
- Browser (test copy of this build, sample IED Feeder01, 1366x768): the header shows Run this IED,
  Simulate / Monitor real device / Skip, then Re-import CID and Delete side by side; Re-import CID
  opens "Re-import the CID of Feeder01" and Cancel closes it with nothing changed; the Files tab
  lists Original file, Edited copy and Remove from project only.

## Limitations

- In Full view the header is hidden (as for Delete); leave Full view to re-import.
