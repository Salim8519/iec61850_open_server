// Terminal layout (TERM-02..04, docs/design/layout.md): tabs on the terminal, status bar below,
// the sessions column folds, full view leaves only the terminal and its bar.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';

const read = (path: string) => readFileSync(new URL(`../../frontend/src/${path}`, import.meta.url), 'utf8');
const tool = read('features/tools/terminal/TerminalTool.tsx');
const css = read('features/tools/terminal/terminal.css');

test('nothing sits between the tabs and the terminal', () => {
  const main = tool.slice(tool.indexOf('const main = <div className="terminal-main"'), tool.indexOf('return <div className={`terminal-tool'));
  const order = ['<TerminalTabs', '<div className="terminal-stack"', '<StatusBar'].map(part => main.indexOf(part));
  assert.ok(order.every(index => index > 0) && order[0] < order[1] && order[1] < order[2], 'tabs, terminal, status bar');
  assert.match(css, /\.terminal-stack \{ position: relative; flex: 1 1 0; min-height: 0; \}/);
  assert.match(css, /\.terminal-main \{ display: flex; flex-direction: column;/);
  assert.match(tool, /<SessionList header=\{header\}/, 'the tool header sits in the sessions column, not above the terminal');
});

test('sidebar and sessions column fold and are remembered', () => {
  assert.match(css, /grid-template-columns: 300px minmax\(0, 1fr\)/);
  assert.match(css, /\.terminal-tool\.folded \{ grid-template-columns: 52px minmax\(0, 1fr\); \}/);
  assert.match(tool, /root\.setAttribute\('data-compact-nav', ''\)/);
  assert.match(tool, /return \(\) => root\.removeAttribute\('data-compact-nav'\)/);
  assert.match(read('styles/layout.css'), /:root:where\(\[data-max~="w1100"\], \[data-compact-nav\]\) \{ --sidebar-width: 72px; \}/);
  const look = read('features/tools/terminal/useTerminalLook.ts');
  assert.match(look, /saveListFilter\(STORE, next/);
  assert.match(look, /setFolded: \(folded: boolean\) => change\(\{ folded \}\)/);
});

test('full view leaves only the terminal and its bar', () => {
  assert.match(tool, /\{!full && <SessionList/);
  assert.match(tool, /<FullView full=\{full\} change=\{setFull\} place=\{TERMINAL_COPY\.fullPlace\}/);
  assert.match(tool, /useFullView\('terminal'\)/);
});
