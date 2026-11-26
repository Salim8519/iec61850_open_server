# 0242 Two-way button: an Off/On double-point control like a breaker

Date: 2026-11-26. Owner, for 0.1.38: a double-state button that acts like a CB or DS, latching by
default, for SCS and LDC commands, in the main objects next to the push button. Decision
[ADR-0151](../../decisions/ADR-0151-two-way-button.md). Layers: Go engine (`project`,
`project/contract`, `runtime`, `runtime/plant`), frontend (`equipment`, `features/diagram`, `copy`),
docs.

## Change

- Go: kind `DOUBLE_BUTTON` with omittable `off_label`/`on_label` (contract `double_button.go`);
  validation uses the switch rules through `isDoublePoint` and words "A two-way button requires a
  DPC control"; `plant.DoublePoint` for command class, On/Off semantics, feedback, start writes,
  test buttons and select; `latchDouble` writes On/Off onto the simulated point when no command is
  linked. Energisation and hints still use `plant.Switches` only.
- Frontend: SLD › Add › Protection & control › Two-way button; canvas body with two halves
  (`TwoWayButtonBody`, `two-way.css`); sheet: ready word pairs or own words (`TwoWayLabels`), start
  position in the button's words, Operate reuses the breaker panel (`SwitchOperate`, now with
  On/Off words), Test shows the button's words plus Moving and Bad; Rotate is hidden for it.
- Release notes 0.1.38: one "New:" line.

## Evidence

- Go: `runtime/plant/double_button_test.go` (DPC class, On/Off and raw values, feedback for Dbpos and
  contacts, test writes), `project/double_button_test.go` (switch mappings accepted, labels kept or
  absent, SPC refused, label length, labels refused on a CB), `runtime/double_button_test.go` on the
  fake workers (DPC On/Off reads back Dbpos 2/1 and is remembered as start position; switch words
  refused; SBO select then operate; latch without a command; press refused). Full `go test ./...`
  passes.
- Frontend: `tests/frontend/twoWayButton.test.ts` (5); all 528 frontend tests pass; `tsc` clean.
  `interlockHints.test.ts` now finds the Operate buttons through `words(first|second)` and still
  checks that a switch says Open/Close and that only busy or a held selection disables them.
- `python studio/tools/verify.py`: PASS (lengths, architecture, docs, history, specs, offline UI,
  GOOSE and Go engine tests).
- Browser (test copy of this build on port 8960, empty data folder, sample IED Feeder01, 1366x768):
  added the button, chose Remote / Local, linked `CTRL/XSWI2.Pos` (state filled from its status);
  Run wrote Off (Remote pressed with a tick); clicking Local sent the DPC (`POST …/operate` 200) and
  the button read back Local in green with a tick; Test › Moving and Bad state showed "Moving (00)"
  and "Bad state (11)" with dashed outlines.
- Independent client: IED Explorer (the separate `studio_control` MMS client process) on
  127.50.0.2:102 sent Close to `Feeder01CTRL/XSWI2.Pos` ("The device operated it
  (direct-enhanced)", stVal on); the SLD button followed to Local without a page action.

## Limitations

- No pulse (momentary) mode; latching only.
- "Put push buttons into point panels" does not move two-way buttons.
- Older apps and the frozen Python engine refuse a project that has a two-way button.
- Commands to real IEDs stay refused on the SLD, as for breakers.
