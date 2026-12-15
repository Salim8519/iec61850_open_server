# 0254 Terminal SSH, remembered passwords and auto-reconnect

Date: 2026-12-15. Owner: "Do all bro i need to close" (SSH with Credential Manager was the next
part of the plan). Phase 2 of [testing/terminal-plan.md](../../testing/terminal-plan.md), decision
[ADR-0154](../../decisions/ADR-0154-terminal-tool.md) (it already names `x/crypto/ssh` becoming a
direct dependency and Credential Manager). Layers: Go engine (new `terminal/ssh`,
`terminal/ssh/sshtest`, `terminal/creds`; questions, link detail and auto-reconnect in
`terminal/session`; secrets routes), page (host key and password prompts, SSH fields, cipher and
countdown in the status bar, shared pop-up focus), docs.

## Change

- **SSH transport** (`internal/terminal/ssh`): sign-in by password, keyboard-interactive (the
  device's own questions, hidden or shown as it asks) or an OpenSSH/PEM key file with passphrase;
  a PTY with the session's terminal type, size, erase key and UTF-8 mode; `window-change`; RFC 4335
  break; keep-alive `keepalive@openssh.com` every 30 s, lost after 3 misses; a wall-clock jump past
  the monotonic clock names the end "PC was asleep". A session with no user name asks for one.
- **Host keys** (TERM-41): `<data>/terminal/known_hosts` in OpenSSH format. First contact asks with
  the SHA256 fingerprint (Trust and connect, Connect once, Cancel); a changed key shows the old and
  new fingerprints with *Don't connect* focused, and nothing is sent until the user picks. The key
  type already trusted is asked for, so a device with two keys is not taken for a change.
- **Old algorithms** (TERM-42): modern lists by default; SHA-1 key exchange, CBC/3DES ciphers,
  SHA-1 MACs and `ssh-rsa`/`ssh-dss` host keys are offered only when the session allows them. A
  device that offers only those is refused with "allow old algorithms in the session". The agreed
  algorithms are read from the server's clear-text KEXINIT; the status bar shows the server and
  cipher and a dashed "Weak encryption" chip when an old one is in use.
- **Questions while connecting** (`session/ask.go`): STATE carries `ask` (host key or prompts);
  the page answers with CONTROL `answer`. The 10 s connect limit is paused while a question is open
  and starts again in full after the answer; Disconnect ends the question.
- **Remembered passwords** (TERM-13, `internal/terminal/creds`): Windows Credential Manager entries
  `ScadaBench/terminal/<project-id>/<session-id>`, written only after the sign-in works, used only
  when the saved session is opened unchanged (protocol, address, user, key file, card), forgotten
  when the device refuses them, deleted with the session or its folder, and by *Forget remembered
  password* (`DELETE /api/v1/terminal/saved/sessions/{id}/secret`). Other systems remember nothing.
- **Auto-reconnect** (TERM-24): per session, off by default. After a lost link (keep-alive, network,
  sleep) the tab counts down 5, 10, 20, then 30 s (`retry_at` in STATE, shown with Stop), at most 30
  tries; never after Disconnect, the device closing the session, a refused sign-in or a changed key.
- **Page**: SSH fields (Sign in with password or key file, key file path, old algorithms), host key
  and password prompts, focus back to the terminal after a question, Send Break for SSH.
- **Shared pop-up fix**: `PopupDialog` focused its X button, because `showModal` runs after React's
  `autoFocus`; typing a password then Enter cancelled the sign-in. A control marked
  `data-autofocus` now takes the focus; the Terminal's dialogs use it.

## Evidence

- Go, all with `-race`: `ssh` (TestSignInMethodsAndWindowSize, TestKeyboardInteractiveQuestions,
  TestKeyFileWithPassphrase, TestARefusedRememberedPasswordIsAskedAgain,
  TestARefusedTypedPasswordIsAskedAgain, TestCancelAndAskedUserName,
  TestChangedHostKeyBlocksBeforeAnyInput, TestConnectOnceAndDontTrust,
  TestTheTrustedKeyTypeIsAskedFor, TestOldAlgorithmsOnlyPerSession,
  TestSilentPeerIsLostAfterThreeMisses, TestBreakReachesTheDevice, KEXINIT parser on random
  bytes) against an in-process x/crypto SSH server; `session` (TestAQuestionPausesTheConnectLimit,
  TestNoReconnectWithoutTheUser, TestTheCountdownStopsAndSomeEndsNeverRetry); `terminalapi`
  TestSecretsNeverReachTheProject through the routes and the WebSocket; `creds` tests. Windows
  `go vet` and `go build ./...` pass; Flask route inventory passes.
- Node: `terminalAsk.test.ts` plus the whole frontend suite (552 pass); `tsc`, `vite build`.
- Chromium against the composed engine and the test SSH server: new SSH session, host key prompt,
  wrong password asked again with "The device refused that password.", sign-in, typing reaches the
  device, status bar "Go · aes128-gcm"; the focus bug was found here and fixed.

## Limitations

- Not run against real devices (OpenSSH, Dropbear, a switch, a relay) or on Windows yet;
  Credential Manager is compiled for Windows but only its memory twin is tested here.
- PuTTY `.ppk` keys are not read (export with PuTTYgen); no SSH agent; no port forwarding, X11 or
  SFTP. Undo of a deleted session brings the session back but not its remembered password.
- Other app pop-ups with `autoFocus` (project file name, a few command screens) still open on the
  X; their focus is unchanged by this change.
