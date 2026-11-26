# ADR-0151: Two-way button, an Off/On double-point control

Accepted: 2026-11-26. Owner, 2026-11-26, for 0.1.38: a session asked for "double state button,
another button, where it act like cb or ds, but for buttons, latch by default, mostly will be used
for scs and ldc commands"; it is a new object in the main objects, like the push button. Change
[0242](../changes/2026/0242-two-way-button.md). Spec [Two-way button](../specs/two-way-button.md).

## Problem

The push button (ADR-0023) is Boolean everywhere: its state is one BOOLEAN point and its only
command is an SPC. Station control functions are often double points with a DPC command: Local /
Remote, Auto / Manual, a function In / Out, Block / Unblock. Testing them needed a breaker symbol,
which carries power and changes energisation, or a point panel row, which shows no held state.

## Decision

1. **New Go-only kind `DOUBLE_BUTTON`** ("Two-way button"), accepted by `kindChoice` like
   POINT_PANEL, TAP_TRANSFORMER and IED; the frozen Python contract does not know it. Its state
   mappings and command are the switch ones: a Dbpos point, one Boolean (`single_to_dbpos`) or the
   open/closed contact pair, and a DPC. `initial_position` is reused (`open` = Off, `closed` = On).
2. **Two omittable labels** `off_label` and `on_label` (1-12 characters; absent = Off/On); other
   kinds refuse them. Documents without a two-way button keep their exact bytes.
3. **Engine reuse, no power.** `plant.DoublePoint` (CB, DS, ES, DOUBLE_BUTTON) drives the command
   class, semantic command, feedback targets, start-position writes, test buttons and select before
   operate. `plant.Switches` stays CB/DS/ES, so energisation and switching hints never see the
   button. Actions are `off`/`on` (wire false/true, Dbpos 1/2); a raw Boolean from the canvas or an
   outside client maps the same way, so an SCS operating the DPC moves the button.
4. **Latching by default.** With a DPC command the button goes the switch way: one-click or step by
   step select before operate, command options, feedback, the remembered start position. Without a
   command it writes On/Off straight onto its simulated state point (`latchDouble`), like a
   latching push button; a point on an IED that is not simulated is refused in words. Real IEDs are
   refused like every SLD command (operated from Tools or Devices only).
5. **Canvas.** No terminals. Two halves with the words; while running each half is a raised button
   (double `wire` border when it sends a DPC) and a click sends that half. The pressed half sits in,
   shows a tick and its state colour; Moving (00) and Bad (11) press neither half, outline both
   dashed amber or red and say so under the button. Stopped, the halves are flat labels.

## Compatibility

Additive: older projects are unchanged. A project with a two-way button opened by an older app or
the Python engine is refused by its contract with the unknown-kind error (as for the other Go-only
kinds). No native, protocol or wire change: the DPC path is the breaker's.

## Rejected

- A double-point mode on PUSH_BUTTON: every Boolean branch (validation, feedback, mapping editor,
  panel conversion, colours) would need a second branch and existing buttons would be at risk.
- Adding the button to `Switches`: it would become a power path in energisation and hints.
- A pulse mode in this change: not asked first; latching covers SCS/LDC tests. Kept as a follow-up.
