// Keys reach only the visible terminal (TERM-32); a focused terminal owns its keys and copy and
// paste are Ctrl+Shift+C and Ctrl+Shift+V (TERM-33).
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';

const read = (path: string) => readFileSync(new URL(`../../frontend/src/${path}`, import.meta.url), 'utf8');

test('keys go only to the focused terminal', () => {
  const view = read('features/tools/terminal/TerminalView.tsx');
  assert.match(view, /if \(!active \|\| !screenRef\.current\) return;\s*screenRef\.current\.fitSoon\(\);\s*screenRef\.current\.focus\(\);/);
  assert.match(view, /aria-hidden=\{!active\}/);
  const css = read('features/tools/terminal/terminal.css');
  assert.match(css, /\.terminal-view \{ position: absolute; inset: 0; visibility: hidden; \}/, 'a hidden terminal cannot take focus');
  assert.doesNotMatch(read('features/tools/terminal/TerminalTool.tsx'), /broadcast|sendAll|multi/i);
});

test('app shortcuts never fire inside the terminal', () => {
  assert.match(read('app/useSaveKey.ts'), /closest\?\.\('\.xterm'\)\) return;/);
  assert.match(read('app/useUndoKeys.ts'), /\['INPUT', 'TEXTAREA', 'SELECT'\]\.includes\(target\.tagName\)/, 'xterm keys come from its textarea');
  const screen = read('features/tools/terminal/terminalScreen.ts');
  assert.match(screen, /if \(key === 'c'\) \{ event\.preventDefault\(\); void this\.copySelection\(\); return false; \}/);
  assert.match(screen, /if \(key === 'v'\)/);
  assert.match(screen, /!event\.ctrlKey \|\| !event\.shiftKey \|\| event\.altKey\) return true;/, 'every other key goes to the device');
});
