# 0249 Tools comes before Test in the sidebar; 0.1.38 notes match Find IEDs

Date: 2026-11-27. Owner, with the 0.1.38 sidebar on screen: "put tools button before test
buttons in the side bar", and not to name such small things in the changelog. Layers: frontend
(`app/places.ts`, `copy/releaseNotes/notes030.ts`), website (`src/data/site.ts`), docs.

## Change

- Sidebar order is Devices, SLD, Tools, Test, then Settings at the bottom. `PLACES` sets the
  order; nothing else depends on it. `docs/design/layout.md` names the five places in order.
- The 0.1.38 Find IEDs note said it scans by itself on open, which change 0248 removed. It now
  says: choose a network card or type addresses, press Search; faster; finds the Lab IEDs.
  The sidebar move is not in the notes (owner rule: user-level changes only, at most 5).
- The website offers 0.1.38.

## Evidence

- `uiStructure.test.ts` checks the new order; frontend tests, tsc and `verify.py` pass.

## Limitations

- None known. Keyboard shortcuts do not use the sidebar position.
