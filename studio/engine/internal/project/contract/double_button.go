package contract

// The two-way button (ADR-0151) is a Go-only diagram kind: an operator control with an Off/On
// double-point state and an optional DPC command, drawn as two halves. It reuses
// initial_position ("open" = Off, "closed" = On) and the switch state mappings. Its two
// labels are omittable, so documents without such a button keep their exact bytes.

// doubleButtonKind is the kind name; the project and runtime packages repeat it.
const doubleButtonKind = "DOUBLE_BUTTON"

// ButtonLabelLimit caps an Off/On label: short words such as "Remote" or "Unblock" fit one
// half of the button without being cut (no truncated UI text).
const ButtonLabelLimit = 12

// buttonLabel is one half's label (1 to ButtonLabelLimit characters).
var buttonLabel = text(1, ButtonLabelLimit, "")
