# Spec: Two-way button

Decision: [ADR-0151](../decisions/ADR-0151-two-way-button.md), amended by
[ADR-0153](../decisions/ADR-0153-two-way-button-general-control.md). Owner requests (2026-11-26,
0.1.38): a double-state button for SCS and LDC commands, latching by default, in the main objects
next to the push button; then "it is general": a double point or two single points (default), a
double command or two single commands, each connected to one state.

## Behaviour contract

- SLD › Add › Protection & control has a Two-way button. It has no wire terminals and never carries
  power: energisation and switching hints ignore it.
- Its two halves carry words: Off/On unless the user picks a ready pair (Out/In, Remote/Local,
  Manual/Auto, Unblocked/Blocked, Disabled/Enabled) or types two words of up to 12 letters. Left is
  Off, right is On.
- Its state comes from two single points, one per half (the default: Off point and On point), or
  one double point (Off 01, On 10; one Boolean also works). Its command is two single commands, one
  per half, each sent with true (the default), or one double command (Off false, On true). Both
  types together are refused; an SPC as the double command is refused in words. Choosing both
  single commands with no state fills the state from their status points.
- While running, a click on a half sends that half: with a DPC like a breaker (one click or select
  before operate step by step, command options), without one straight onto its simulated point.
  The last half sent is the next start position. A real IED is never commanded from the SLD.
- A half without its own single command cannot be clicked and says why.
- An outside client operating the DPC, or either single command with true, moves the button. The pressed half shows a tick; Moving (00)
  and Bad (11) press neither half and are named under the button.

## Rules

| ID | Rule | Enforced by |
| --- | --- | --- |
| TWB-01 | A two-way button is commanded by a DPC with On/Off (true/false), refuses the switch words, and is a double point that is never a power switch. | `studio/engine/internal/runtime/plant/double_button_test.go::TestDoubleButtonCommandRules` |
| TWB-02 | On writes Dbpos 2 and Off Dbpos 1 (or the matching Boolean and contact pair); the test buttons use Off, On, Moving and Bad. | `studio/engine/internal/runtime/plant/double_button_test.go::TestDoubleButtonFeedback` |
| TWB-03 | It accepts the switch state mappings, keeps its labels (none saved for Off/On), refuses an SPC, over-long or empty labels, and labels on other kinds. | `studio/engine/internal/project/double_button_test.go::TestDoubleButtonAcceptsSwitchMappings`, `studio/engine/internal/project/double_button_test.go::TestDoubleButtonRefusals` |
| TWB-04 | With a DPC, On and Off are sent, read back and remembered as the start position; select before operate works as for a breaker. | `studio/engine/internal/runtime/double_button_test.go::TestDoubleButtonSendsItsDPC`, `studio/engine/internal/runtime/double_button_test.go::TestDoubleButtonSelectsBeforeOperate` |
| TWB-05 | Without a command, On and Off are written onto the simulated point; press is refused in words. | `studio/engine/internal/runtime/double_button_test.go::TestDoubleButtonLatchesWithoutCommand` |
| TWB-06 | The canvas names the reported state in the button's words and presses one half, or none while moving or bad. | `studio/tests/frontend/twoWayButton.test.ts::the reported double point presses one half, or none while moving or bad` |
| TWB-07 | Each half may carry its own SPC (not beside a DPC, never on other kinds); a half sends its SPC with true, a half without one is refused in words, and deleting an IED clears only its half. | `studio/engine/internal/project/double_button_test.go::TestDoubleButtonTwoSingleCommands`, `studio/engine/internal/runtime/double_button_pair_test.go::TestDoubleButtonHalfSendsItsSingleCommand` |
| TWB-08 | An outside true on a half's SPC moves the button to that half; false leaves it. | `studio/engine/internal/runtime/double_button_pair_test.go::TestOutsideSingleCommandMovesTheMatchingHalf` |
| TWB-09 | The app defaults to two single points and two single commands, picks each half's command and speaks of points and commands, never of switchgear. | `studio/tests/frontend/twoWayButton.test.ts::each half can send its own single command; one double command still serves both`, `studio/tests/frontend/twoWayButton.test.ts::the two-way button speaks of points and commands, never of breakers or switches` |
