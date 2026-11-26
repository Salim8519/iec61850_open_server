# 0245 Two-way button: a general control, two single points and two single commands

Date: 2026-11-26. Owner, for 0.1.38: the two-way button is general, not only switchgear; it accepts
a double point or two single points (default), and a double command or two single commands, each
connected to one state. Decision [ADR-0153](../../decisions/ADR-0153-two-way-button-general-control.md).
Layers: Go engine (`project`, `project/contract`, `runtime`), frontend (`features/diagram`,
`equipment`, `copy`), docs.

## Change

- Go: omittable `off_control` / `on_control` (contract); `validateButtonCommands` (SPC of a project
  IED, not with `control_binding`, refused on other kinds); IED delete and re-import handle each
  half (`double_button_links.go`); `planCommand` sends the half's SPC with true and refuses a half
  without a command in words; `feedback` maps an outside true SPC to its half.
- Frontend: `TwoWayCommands` (command type, IED, one SPC per half; a pair fills the state from the
  SPC statuses); state editor "Two single points: <Off> and <On>" by default and "One double
  point"; canvas and Operate halves send their own command, a half without one is disabled with
  the reason, the double border only on halves that send; kind code "Two-state control".
- Release notes 0.1.38 cut to 5 user-level bullets (owner rule, enforced by `whatsNew.test.ts`).

## Evidence

- Go: `project/double_button_test.go::TestDoubleButtonTwoSingleCommands` (pair kept, one half alone,
  DPC as a half, unknown control, pair with DPC, fields on a CB refused; IED delete clears only its
  half); `runtime/double_button_pair_test.go` (On half sends its SPC with true, Off point cleared,
  button On and remembered; a half without a command refused in words; outside true/false mapping).
  `python studio/tools/verify.py`: PASS. `runtime::TestOperateTiming` (a breaker's real MMS operate
  timing, a path this change does not enter) failed in two full parallel runs while other sessions
  were busy on this PC; alone it passed 3 of 3 and the runtime package passed twice on its own.
- Frontend: 530/530 tests (new: per-half commands, general wording, defaults; Operate source rule
  updated), `tsc` clean.
- Browser (own test copy of this build, port 8963, 1366x768, simulated E04_BCU, private data, the
  screenshots went to the owner only): Remote / Local button set to two single commands
  GGIO2.SPCSO001 / SPCSO002; the state filled itself with their two status points; Run started on
  Local; clicking Remote sent `POST …/operate` 200, the worker read SPCSO001.stVal true and the
  engine wrote SPCSO002.stVal false, Remote pressed with a tick; clicking Local pressed Local.
- Independent client: IED Explorer (the separate `studio_control` process) operated
  `E04_BCUMaster/GGIO2.SPCSO001` with true on 127.50.0.3:102 ("The device operated it"); the SLD
  button moved to Remote without a page action.

## Limitations

- A half's single command always sends `true`; a device that wants `false` on an SPC is not served.
- Two halves on two different IEDs can be saved by the engine but the sheet picks both from one IED.
- Older apps and the Python engine refuse a project with a two-way button (as in ADR-0151).
