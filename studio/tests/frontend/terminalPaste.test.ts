// Paste safety (TERM-34): text with a line break is shown first, control characters are named,
// right-click opens a menu and never pastes by itself.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { PASTE_COPY } from '../../frontend/src/copy/terminal.ts';
import { checkPaste } from '../../frontend/src/features/tools/terminal/pasteCheck.ts';

const read = (path: string) => readFileSync(new URL(`../../frontend/src/${path}`, import.meta.url), 'utf8');

test('multi-line paste asks first', () => {
  assert.deepEqual(checkPaste('show version'), { lines: 1, ask: false, control: false, preview: ['show version'] });
  const two = checkPaste('conf t\r\nreload\r\n');
  assert.equal(two.ask, true);
  assert.equal(two.lines, 2);
  assert.equal(checkPaste('a\u0003b').control, true);
  assert.equal(PASTE_COPY.lines(2, 'Bay 1 switch (10.0.0.2:22)'),
    'You are pasting 2 lines into Bay 1 switch (10.0.0.2:22). Each line runs as a command.');
  const screen = read('features/tools/terminal/terminalScreen.ts');
  assert.match(screen, /host\.addEventListener\('paste', event => \{\s*event\.preventDefault\(\);\s*event\.stopImmediatePropagation\(\);/);
  assert.match(screen, /addEventListener\('contextmenu', event => \{ event\.preventDefault\(\); hooks\.menu/);
  assert.match(screen, /rightClickSelectsWord: false/);
  const tool = read('features/tools/terminal/TerminalTool.tsx');
  assert.match(tool, /if \(report\.ask \|\| report\.control\) setDialog\(\{ kind: 'paste'/);
});
