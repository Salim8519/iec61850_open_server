// Every session shows its protocol and address (TERM-05); states differ by words, symbol and
// border, never colour alone (TERM-06).
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { protocolBadge, sessionAddress, STATE_WORDS } from '../../frontend/src/copy/terminal.ts';

const read = (path: string) => readFileSync(new URL(`../../frontend/src/${path}`, import.meta.url), 'utf8');

test('every session shows protocol and address', () => {
  assert.equal(sessionAddress({ protocol: 'ssh', host: '10.10.1.22', user: 'admin' }), 'admin@10.10.1.22:22');
  assert.equal(sessionAddress({ protocol: 'telnet', host: '10.0.0.1' }), '10.0.0.1:23');
  assert.equal(sessionAddress({ protocol: 'tcp', host: 'fe80::1', port: 4001 }), '[fe80::1]:4001');
  assert.deepEqual(['ssh', 'telnet', 'serial', 'tcp'].map(protocolBadge), ['SSH', 'TEL', 'COM', 'TCP']);
  for (const file of ['SessionList.tsx', 'TerminalTabs.tsx', 'StatusBar.tsx']) {
    const source = read(`features/tools/terminal/${file}`);
    assert.match(source, /className="protocol-badge"/, file);
    assert.match(source, /className="terminal-address"/, file);
  }
  assert.match(read('features/tools/terminal/terminal.css'), /\.terminal-address \{ font-family: 'Cascadia Mono', Consolas, monospace;/);
});

test('states differ by words, symbol and border', () => {
  const symbols = Object.values(STATE_WORDS).map(state => state.symbol);
  assert.equal(new Set(symbols).size, 5);
  assert.deepEqual(Object.values(STATE_WORDS).map(state => state.words), ['Connecting', 'Connected', 'Closed', 'Failed', 'Waiting']);
  const css = read('features/tools/terminal/terminal.css');
  for (const [state, border] of [['connecting', 'dotted'], ['closed', 'dashed'], ['failed', 'double'], ['waiting', 'dotted; border-width: 2px']]) {
    assert.match(css, new RegExp(`\\.terminal-tab\\[data-state="${state}"\\] \\{[^}]*border-style: ${border}`), `tab ${state}`);
    assert.match(css, new RegExp(`\\.terminal-state\\[data-state="${state}"\\] \\{[^}]*border-style: ${border}`), `status ${state}`);
  }
  assert.match(read('features/tools/terminal/TerminalTabs.tsx'), /<span className="sr-only">\{state\.words\}<\/span>/);
});
