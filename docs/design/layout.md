# Fixed visual design (v2, ADR-0032; Raised panels, ADR-0147)

| Token | Value |
| --- | --- |
| Background | Steel #D5DBE3 workspace; white sidebar with a soft edge shadow (change 0238); canvas #E9EDF2 |
| Surface | #FFFFFF raised panels (top bar, cards, sheets); wells #F4F6F9 with #B9C2CE edge for tables, facts and read-only fields |
| Depth | Four shadows only (ADR-0147 R12): raise/hover/press for controls, panel, pop for menus and dialogs, inset for wells; no gradients |
| Text / secondary / tertiary | #0F172A / #1F2937 / #374151 (ADR-0094) |
| Border | #B6BDC7 inner lines; frames #6B7280 (cards, list rows, shell, 2 px dividers); controls #374151, hover #111827; #A9B1BD kept for the diagram; 1.5 px (`--line`), ADR-0034/0094 |
| Accent | #2563EB on #EFF6FF (one accent only) |
| Success / Warning / Error | #15803D / #B45309 / #B91C1C with soft tints |
| Font | System UI, 15 px base, scale 13/15/17/20/26, line-height 1.5, rem units |
| Controls | 40 px high, primary actions 44 px, 8–10 px radius, 20 px icons |
| Contrast | WCAG AA for text, accent and status colours (enforced by a test) |

Shell: 232 px white sidebar (edge shadow, open place raised) with five places (Devices, SLD, Tools, Test; Settings at the
bottom with Activity) that collapses to 72 px icons below 1100 px; a 64 px top bar
with page title, one-line subtitle, File menu, run state words and one Run/Stop button (8 px corners; only status is round, ADR-0147). The run state
shows ○ stopped, ◐ some IEDs (amber dashed, white *Stop all*) or ● all IEDs (green *Stop*); green
means everything runs (change 0106).
Pages scroll inside a centred 1440 px column with 20 px gaps between cards, except open tools
and Devices, which fill the window (ADR-0064): a side column and panes that scroll on their own,
the page itself never scrolls; below 1000×620 they stack and the page scrolls again.
Targets: 1366×768 and 1920×1080. Fit to window (ADR-0111): below 1440×800 the whole app is this
layout evenly smaller (never below 80%, Settings › Display can keep 100%); the 1100 px and 1000×620
limits apply to the fitted layout, so a 14-inch laptop (about 1280×640) shows the 1600×800 view at 80%.

Waiting (change 0105): every wait a person would notice shows the shared Spinner (turning ring and
words saying what is happening; a calm "still working" line after 8 s); a slow project action shows
its words in the top bar run state; a list never says "no match" before its first answer arrives.
Updates (ADR-0071): one quiet line above Settings when a newer version exists, hidden with ×.

Calm rules: one title and one subtitle per page; one primary action per area; rare
options inside a single "Advanced" disclosure; hints only in empty states, wizards
and unclear settings (longer ones behind a "?" HelpTip); jargon through a "?" InfoTip. No gradients, decorative
dashboards, external fonts or remote runtime assets.

Diagram: full-height canvas on #E9EDF2 with #B4BCC8 dots, #1F2937 2.5 px wires and
white symbol cards outlined #7D8796, with a floating toolbar (Add, Undo, Redo) and
zoom controls bottom-left. Add opens large labelled tiles grouped Switching,
Measuring, Protection & control, Drawing. The 380 px right sheet appears only when
something is selected: status pill, Operate (while running), name and start position,
"comes from" / "goes to" connections, then Advanced and object actions. For a CB/DS/ES the
Operate section holds Open/Close, the SBO hint and countdown box under them (dashed accent
frame, wrapping words) and the folded *Command options* (ADR-0108).

Devices: 280 px list column with its own scroll (Import with *Select* beside it, filter bar, compact rows: name, data
points, then the role/status pills on their own line so they are never cut, change 0097) beside one
detail card: a one-line header (name, "N points · N controls · N notes", ?, *Run this IED* or
*Connect*, *Simulate* / *Monitor real device* / *Skip*, ADR-0068, names change 0142), one role line (who publishes,
address, "reachable from this PC only" or the network card) and tabs Overview (thin stats line), Data points (table
fills the height), Compare with SCD (real devices), Signal flow and Files. Test and Settings switch
sections with a segmented control.

Tool pages (ADR-0064): a header row (All tools, title, the tool's own switch such as Act as), then
either a settings column (status, inline errors and the primary button kept at its bottom) beside
tabs that fill the rest, or a one-row toolbar above the results. Every list has the shared filter
bar (search, chips with a tick when on, "N of M · Clear"). Long explanations sit behind "?".

Point types (ADR-0095): every list of points shows one type badge (SP, DP, IS, MV, CT, SC, DC, SE,
CM, CF, TX, AT, UN: letters and symbol, colour from the `--kind-*` tokens) and a 5 px left edge in
the same colour; commands have a double border, helpers and unknown types a dotted one. Every point
list filters by one "All types" list with counts, and rows take one line (`compact-rows`). Signal
pickers (ADR-0113) show the types as chips instead (badge, name, count; two columns in a sheet, the
chosen one ticked), the slot's type chosen with a one-line reason, an object select with counts and a
dashed accent box of suggestions above the list. A value
that can be changed shows a ✎ pin and a dashed line; values that change by themselves show "⟳ auto".
Full view: the big lists (Devices data points, gateway, master, converter, SNMP, Explorer) have a
*Full view* button at the end of the tab row; the list then fills the window under a slim dark bar
(place, facts, the main start/run button, *Exit full view (Esc)*), remembered per list.

Terminal (Tools › Terminal, ADR-0154): the app sidebar shows icons only (72 px, the narrow layout's
rule through `data-compact-nav`) while the tool is open. Left, a 300 px sessions column (folds to a
52 px strip): the tool header, *New session*, folder and fold buttons, a filter, "Saved in the project
…", folders and rows (protocol badge, bold name, monospace `user@host:port`). Right, the terminal:
dark tab strip directly on it (state symbol, badge, name, address, ×; border dotted connecting, solid
connected, dashed closed, double failed), the screen (`#0B0F14`, palette ≥ 10:1), then one slim
status bar (state pill in words, badge, address, reason, Disconnect/Reconnect, View only, Break,
Find, Copy all, theme, Full view). Nothing sits above the terminal. Protocol badges: SSH solid accent,
TEL dashed amber, COM double violet, TCP dotted.

Live colouring (running only): live red solid 4 px, maybe live amber dotted, dead grey
dashed, earthed green dash-dot, earth fault purple long dash 5 px; a bottom-right legend
names each style. Switching hints use an amber dashed box with an icon and words.

Status display: words + icon + border pattern (solid good/info, dotted waiting,
dashed warning/off, double problem); colour only repeats the words. Library category
accents describe equipment families, never energized or protection state.

Equipment (ADR-0045): CB body fills with a whole conductor when closed and is hollow
with a broken conductor when open; DS/ES blades (IEC contact bar) swing 40° open; all
move over 300 ms after confirmed feedback. Symbol strokes thicken in zoom bands (3/4/5.5)
and a confirmed position change pulses a blue ring twice; Unknown/Invalid never
resemble Open; reduced motion disables interpolation and holds a static ring. Trip relay states Reset/Operated/Awaiting/Invalid; push button
has no terminals and is pressed by clicking it. Relay panels show one row per signal
with a value chip (filled 1, hollow 0, dashed —). State fills (ADR-0026) colour only
the moving part; Intermediate is dashed amber and Invalid dashed red. The tap-changer transformer
(ADR-0109) is a 132 px card: "HV", two circles with a diagonal tap arrow, "LV", the name, a tap pill
("Tap 9 / 1–17"), an Auto badge (solid accent border, robot icon) or Manual badge (dashed grey border,
hand icon) and, while running, the LV voltage, the regulator line and ▲ Raise / ▼ Lower (26 px).

Signal layers (ADR-0065, ADR-0112): two toolbar switches with On/Off words. IEDs are IED components:
a 200 px card (white, 1 px accent border, 3 px accent top, 8 px radius, no terminals) with a soft
accent header (22 px IED icon, full name 13 px bold, wrapped), a state pill (green filled dot and
border "Simulated · running"; dotted "stopped"; dashed "Real device" or "Skipped in runs"), the GOOSE
line ("Sends 2 messages · gets 1", grey "No GOOSE") and, with the layers on, problem lines (dashed
amber "⚠ GOOSE lost from …", dotted while waiting) and "◉ n read". No "G" marks or name tags.
Toolbar: "N senders outside project ▾" and "N IEDs not on the drawing ▾" (340 px lists, *Add* per
IED); Add › *IEDs and GOOSE*: *IED* tile and *Add all GOOSE IEDs* tile. A pulse is one 5 px accent dot
(hollow and dashed when expected). One change (ADR-0103) is a 2.5 px accent outline on its origin,
one chip at its top-left (11.5 px bold, 1.5 px accent border, 7 px radius, dashed when expected,
"✓"/"→" before the words) and one 2 px orthogonal line per receiving component with 8 px rounded
corners via a shared lane 36 px above the drawing, passing the top of the sender's component; above
each receiving component a small 11.5 px bold accent line ("✓ got it", "← FEED1 · Open") for 2 s;
under the sender one dashed grey chip "also TR5 · not on drawing"; all fade by 2 s. A sender with no
place keeps a faint 1.5 px curve flying into the receiving component. Point panel rows in a GOOSE
message carry an 11 px "GOOSE" pill (accent outline, soft accent fill).
