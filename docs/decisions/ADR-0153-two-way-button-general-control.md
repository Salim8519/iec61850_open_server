# ADR-0153: Two-way button as a general two-state control

Accepted: 2026-11-26. Owner, 2026-11-26, for 0.1.38: "the two way button should not be treated as
just made for the switchgear, it is general, it should accept double points, or two single points
(defaults), and it should accept double command or two single commands, each connected to one state
and so on, this button can cover many other areas later on". Amends
[ADR-0151](ADR-0151-two-way-button.md). Change [0245](../changes/2026/0245-two-way-button-general.md).
Spec [Two-way button](../specs/two-way-button.md).

## Problem

ADR-0151 built the two-way button on the breaker rules: one DPC command, wording such as "position
point" and "breaker/switch controls". Many station functions are two single points and two single
commands instead: a "Remote" SPC and a "Local" SPC, an "In" and an "Out" command. They could not be
linked, and the sheet spoke of switchgear.

## Decision

1. **Two single commands, Go-only.** Two omittable fields `off_control` and `on_control` (each a
   ControlBinding to an SPC of a project IED) on DOUBLE_BUTTON only. A half sends its own SPC with
   `true`; one half may have a command alone (the other half is then refused in words and disabled
   in the app). They never sit beside `control_binding` (the one DPC): validation refuses both.
2. **Engine path.** `planCommand` picks the half's SPC (`buttonCommand`), so direct and select before
   operate, command options, feedback onto the state points and the remembered start position work
   as for the DPC. The SPC's own status is written by the device; the other point is written by the
   engine. An outside client operating either SPC with `true` moves the button to that half
   (`pairAction`); `false` leaves it.
3. **Defaults in the sheet.** State: "Two single points: <Off word> and <On word>" first (mapping
   `contacts_to_dbpos`, open = Off, closed = On), or "One double point". Command: "Two single
   commands (SPC), one per half" first, or "One double command (DPC)". Choosing both single
   commands without a state fills the state from their status points, as a DPC fills its own.
4. **General words.** Kind code "Two-state control"; "double commands" / "single commands" instead
   of "breaker/switch controls"; points and commands named by the button's own words.
5. **Links.** Deleting an IED clears only the half whose command was on it; re-import keeps each
   half's command that the new file still has.

## Compatibility

Additive and Go-only like ADR-0151: documents without the two fields keep their exact bytes; the
Python engine never sees a two-way button. Existing buttons with a DPC stay "One double command".
No native or wire change: an SPC operate is the push button's path.

## Rejected

- Reusing `control_binding` for the On half and a new field for Off: one half would behave
  differently and a DPC and an SPC would share a field.
- A separate "two-command button" kind: the owner wants one general button.
