// Development and the packaged app (TERM-65): the dev proxy forwards the terminal's WebSocket and
// the xterm packages are pinned exactly, so both run the same files.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';

const read = (path: string) => readFileSync(new URL(`../../frontend/${path}`, import.meta.url), 'utf8');

test('dev proxy forwards the terminal websocket', () => {
  assert.match(read('vite.config.ts'), /proxy: \{ '\/api': \{ target: 'http:\/\/127\.0\.0\.1:8765', ws: true \} \}/);
  const dependencies = JSON.parse(read('package.json')).dependencies as Record<string, string>;
  for (const name of ['@xterm/xterm', '@xterm/addon-fit', '@xterm/addon-webgl', '@xterm/addon-search']) {
    assert.match(dependencies[name], /^\d+\.\d+\.\d+$/, `${name} is pinned`);
  }
  assert.match(read('src/features/tools/terminal/TerminalView.tsx'), /import\('\.\/terminalScreen'\)/, 'xterm is a lazy chunk');
});
