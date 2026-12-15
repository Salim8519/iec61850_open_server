// Telnet in the session dialog (TERM-43, TERM-23): the start mode and the NOP keep-alive are
// offered only for Telnet, the keep-alive is sent as whole seconds from 0, and the words say
// what they do.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { DIALOG_COPY } from '../../frontend/src/copy/terminal.ts';

const dialog = readFileSync(new URL('../../frontend/src/features/tools/terminal/SessionDialog.tsx', import.meta.url), 'utf8');

test('Telnet start and keep-alive are shown for Telnet only', () => {
  assert.match(dialog, /const telnet = draft\.protocol === 'telnet';/);
  assert.match(dialog, /\{telnet && select\(DIALOG_COPY\.telnetMode, 'telnet_mode', DIALOG_COPY\.telnetModeChoices\)\}/);
  assert.match(dialog, /\{telnet && <label className="terminal-field"><span>\{DIALOG_COPY\.keepAlive\}/);
});

test('the keep-alive is whole seconds, never negative', () => {
  assert.match(dialog, /keepalive_s: Math\.max\(0, Math\.trunc\(Number\(event\.target\.value\)\) \|\| 0\)/);
  assert.match(dialog, /min=\{0\} max=\{3600\}/, 'the engine accepts 0 to 3600');
});

test('on Telnet the usual Enter is named CR NUL, as it is sent', () => {
  assert.match(dialog, /telnet \? DIALOG_COPY\.telnetEnterChoices : DIALOG_COPY\.enterChoices/);
  assert.deepEqual(DIALOG_COPY.telnetEnterChoices.map(([value]) => value), DIALOG_COPY.enterChoices.map(([value]) => value));
  assert.match(DIALOG_COPY.telnetEnterChoices[0][1], /^CR NUL/);
});

test('Active is the first, usual start and the words name what they do', () => {
  assert.deepEqual(DIALOG_COPY.telnetModeChoices.map(([value]) => value), ['active', 'passive']);
  assert.match(DIALOG_COPY.keepAlive, /0 = off/);
  assert.match(DIALOG_COPY.keepAliveHint, /NOP/);
});
