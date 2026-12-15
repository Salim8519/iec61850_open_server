# 0250 Terminal plan: decision, proposed spec, build design and proof plan

Date: 2026-12-15. Owner: a Terminal "clean, high contrast, full support for ssh, telnet …",
"saving sessions with clear ip and protocols just like moba xterm", "Same level of putty and
mobaxterm", then "Set the final plan / Design and coding / Ask me for doubts". The owner accepted
the reworked design canvas ("Accepted design") and answered the plan questions (recorded in
ADR-0154). Layers: docs only. No product code, project format, route or dependency changes yet.

## Change

- [ADR-0154](../../decisions/ADR-0154-terminal-tool.md): Terminal is a Tools page; runs inside the
  Go engine; SSH, Telnet, serial and raw TCP in version 1 (local shell later); sessions saved
  automatically in the project under Go-only key `terminal`; secrets only in Windows Credential
  Manager; part of the license gate; approved layout; pinned dependencies and measured cost.
- [Proposed spec](../../specs/proposed/terminal.md): 45 rules `TERM-01`..`TERM-65`, each with the
  test that will enforce it, defaults, and the open questions left for the owner.
- [Build design](../../architecture/terminal.md): data path, open/attach flow, binary frames,
  exactly-once input with connection epoch, output ring and credit window, end reasons,
  transports, project shape, package and file list, dev/packaged parity.
- [Build and proof plan](../../testing/terminal-plan.md): six phases, fault/fuzz/soak/speed
  gates, PuTTY byte comparison and the device evidence matrix.
- Indexes: decisions, changes, proposed specs (`TERM` prefix reserved) and `docs/INDEX.md`.

## Evidence

- Engine size, measured on scratch copies of `studio/engine` cross-compiled for windows/amd64 with
  the release flags (`-H windowsgui -s -w`): 19.25 MB today, 19.93 MB with `x/crypto/ssh`,
  `go.bug.st/serial` v1.6.4 and `coder/websocket` v1.8.15 linked and used (+0.68 MB). The same
  libraries as a separate program: 6.32 MB. Engine source today: 104,906 non-test lines.
- xterm.js 6.0.0 with the webgl, fit and search addons: about 800 KB, 205 KB gzip.
- Newer `go.bug.st/serial` (v1.7+) and `coder/websocket` (v1.8.16) require Go 1.26; the plan
  pins the Go 1.24-compatible versions.
- Terminal theme colours computed: dark 10.1-17.5:1, light 6.5-17.9:1, badges 4.9-8.3:1.
- `python studio/tools/verify.py` passes with the new documents.

## Limitations

- Planned only. Nothing is built; no rule is enforced; Studio must not claim a terminal until
  phase 6 evidence exists.
- Open questions in the spec: the real devices for the evidence record, whether an open session
  is cut when the trial ends (proposed: no), and auto-reconnect in version 1 (proposed: yes,
  off by default).
- The frozen Python engine will not keep `project.terminal` when it saves a project (as with
  `project.snmp`).
