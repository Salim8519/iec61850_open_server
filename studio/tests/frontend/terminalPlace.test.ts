// Tools › Terminal (ADR-0154): a tool, not a place, and hidden where the engine has no terminal.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { TOOLS } from '../../frontend/src/copy/tools.ts';

const read = (path: string) => readFileSync(new URL(`../../frontend/src/${path}`, import.meta.url), 'utf8');

test('terminal is a tool, not a place', () => {
  assert.ok(TOOLS.some(card => card.id === 'terminal' && card.name === 'Terminal'));
  assert.doesNotMatch(read('app/places.ts'), /terminal/i);
  assert.match(read('features/tools/ToolsPage.tsx'), /tool === 'terminal' && <TerminalTool header=\{header\(\)\}/);
});

test('tool is hidden without the terminal routes', () => {
  const page = read('features/tools/ToolsPage.tsx');
  assert.match(page, /TOOLS\.filter\(card => card\.id !== 'terminal' \|\| terminal\)/);
  const api = read('api/terminal.ts');
  assert.match(api, /response\.status !== 404/);
  assert.match(api, /catch \{\s*return false;/);
});
