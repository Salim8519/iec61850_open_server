# Substation Studio documentation

- [LLM start here](llm/START-HERE.md)
- [Current engineering handover](HANDOVER.md)
- [Architecture boundaries](architecture/boundaries.md)
- [Runtime and contracts](architecture/runtime.md)
- [Project and SCL preservation](architecture/project-format.md)
- [Network lifecycle](architecture/networking.md)
- [Go engine plan](architecture/go-engine/README.md)
- [HTTP and event API](reference/API.md)
- [Core algorithms](reference/ALGORITHMS.md)
- [File ownership map](reference/FILE-MAP.md)
- [Fixed layout](design/layout.md)
- [Interactions](design/interactions.md)
- [Append-only engineering history](history/INDEX.md)
- [Feature specifications](specs/README.md) (tool pages: [tool layout](specs/tool-layout.md); [SLD signal layers](specs/signal-layers.md); newest: [point picker](specs/point-picker.md))
- Clipped-text browser check: `studio/tools/clip_check.js` (run at 1366×768, change 0097)
- [Decisions](decisions/INDEX.md)
- [Changes](changes/INDEX.md)
- [Acceptance and evidence](testing/acceptance.md)
- [Known issues](known-issues.md)
- [Fix plan from the 2026-11-19 code review](testing/fix-plan-2026-11-19.md)
- [Speed and network trials plan (2026-11-20)](testing/speed-trials-plan-2026-11-20.md) and its
  [results](testing/speed-trials-results-2026-11-20.md) (harness: `studio/tools/trials/`; details:
  [network](testing/speed-trials-network-2026-11-20.md), [locks and ownership](testing/speed-trials-locks-2026-11-20.md), [screen](testing/speed-trials-screen-2026-11-20.md), [Run and Stop](testing/speed-trials-runstop-2026-11-20.md))
- [Release 0.1.35: owner checks before publishing (2026-11-20)](testing/release-0.1.35-owner-checks.md)
- [Terminal plan (2026-12-15, not built)](testing/terminal-plan.md): [ADR-0154](decisions/ADR-0154-terminal-tool.md),
  [proposed spec](specs/proposed/terminal.md), [build design](architecture/terminal.md)

Development rules live in the repository-root AGENTS.md. Status statements refer
to evidence in change records; planned features are not delivered features.
