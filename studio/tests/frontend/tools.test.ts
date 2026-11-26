import assert from 'node:assert/strict';
import { readdirSync, readFileSync, statSync } from 'node:fs';
import { join } from 'node:path';
import test from 'node:test';
import { TOOLS } from '../../frontend/src/copy/tools.ts';

const SRC = new URL('../../frontend/src/', import.meta.url).pathname.replace(/^\/([A-Za-z]:)/, '$1');
const read = (path: string) => readFileSync(join(SRC, path), 'utf8');
const files = (folder: string): string[] => readdirSync(join(SRC, folder)).flatMap(name => {
  const path = `${folder}/${name}`;
  return statSync(join(SRC, path)).isDirectory() ? files(path) : /\.tsx$/.test(name) ? [path] : [];
});

test('every tool card has a name, one plain line and a hint', () => {
  assert.ok(TOOLS.length >= 1);
  assert.equal(new Set(TOOLS.map(card => card.id)).size, TOOLS.length);
  for (const card of TOOLS) {
    assert.ok(card.name.length > 3 && card.name.length <= 40, card.id);
    assert.ok(card.line.length > 20 && card.line.length <= 100, card.id);
    assert.ok(card.hint.length > 40 && card.hint.length <= 220, card.id);
  }
});

test('every listed tool opens a built tool view', () => {
  const page = read('features/tools/ToolsPage.tsx');
  for (const card of TOOLS) {
    assert.match(page, new RegExp(`tool === '${card.id}' && <`), `${card.id} has no view`);
    assert.match(page, new RegExp(`${card.id}: `), `${card.id} has no icon`);
  }
});

test('GOOSE and Sampled Values traffic is shown only in Tools', () => {
  const users = files('features').filter(path => /<(GooseTraffic|SvTraffic) /.test(read(path)));
  assert.deepEqual(users, ['features/tools/TrafficTool.tsx']);
  assert.match(read('features/settings/NetworkSettings.tsx'), /openTraffic/);
});

test('an open tool always offers the way back to the list', () => {
  assert.match(read('features/tools/ToolsPage.tsx'), /onClick=\{\(\) => openTool\(null\)\}/);
});

test('find IEDs: choose a network card and press Search; nothing scans by itself', async () => {
  const { FIND_MODE_COPY } = await import('../../frontend/src/copy/find.ts');
  const wifi = { card_name: 'Wi-Fi', range: '172.20.0.0/20', count: 4094, state: 'scan', kind: 'wifi' };
  assert.equal(FIND_MODE_COPY.networkOption(wifi), 'Wi-Fi · 172.20.0.0/20 (4,094 addresses)');
  assert.equal(FIND_MODE_COPY.networkOption({ ...wifi, card_name: 'ScadaBench Lab', range: '14 IEDs running', kind: 'virtual_lab' }),
    'ScadaBench Lab · 14 IEDs running');
  assert.equal(FIND_MODE_COPY.networkOption({ ...wifi, card_name: 'ScadaBench Lab', state: 'empty', kind: 'virtual_lab' }),
    'ScadaBench Lab · no IEDs running (press Run)');
  assert.equal(FIND_MODE_COPY.networkOption({ ...wifi, card_name: 'Ethernet', range: '172.26.0.0/24', state: 'down' }),
    'Ethernet · 172.26.0.0/24 · not connected');
  assert.equal(FIND_MODE_COPY.willCheck(4, 'Ethernet', '172.26.0.251'), 'Will check 4 addresses from Ethernet (172.26.0.251).');
  assert.equal(FIND_MODE_COPY.willCheck(1, 'Specific range', ''), 'Will check 1 address. Windows chooses the card.');
  const page = read('features/tools/find/FindTool.tsx') + read('features/tools/find/useFindScan.ts');
  assert.doesNotMatch(page, /findApi\.(auto|include|mode)|new_only/, 'no automatic scan, no Include, no mode');
  assert.match(page, /findApi\.search\(choice/, 'a scan starts only from the Search button with the chosen network');
  assert.match(page, /networks\.chosen/, 'the engine decides the first choice');
  assert.doesNotMatch(page, /kind === 'ethernet'|'wifi'/, 'the page never decides which card to use');
  assert.match(read('features/tools/find/FindResults.tsx'), /FullViewButton/, 'the results have Full view like the other lists');
});

test('explorer sends a command only through the confirmation step and never writes', () => {
  const sources = files('features/tools/explorer').map(read).join('\n') + read('api/tools.ts');
  for (const word of ['writeObject', '/write', 'setValue(']) {
    assert.ok(!sources.includes(word), `explorer must not mention ${word}`);
  }
  // ADR-0104: the panel sends typed Select / Operate / Cancel; the old operate call has no caller.
  const callers = files('features/tools').filter(path => read(path).includes('explorerApi.command('));
  assert.deepEqual(callers, ['features/tools/explorer/CommandPanel.tsx']);
  assert.deepEqual(files('features/tools').filter(path => read(path).includes('explorerApi.operate(')), []);
  const panel = read('features/tools/explorer/CommandPanel.tsx');
  assert.ok(/onClick=\{\(\) => send\(pending\)\}/.test(panel), 'select/operate start only from the confirm button');
  assert.ok(/setPending\(\{ action: sbo \? 'select' : 'operate'/.test(panel), 'every first step asks for confirmation');
  assert.ok(read('api/tools.ts').includes("confirm: true"), 'the API call carries the confirmation');
  assert.ok(read('api/tools.ts').includes("confirm: action !== 'cancel'"), 'typed select/operate carry it too');
});

test('command choices follow the MMS types Explorer shows', async () => {
  const { commandChoices } = await import('../../frontend/src/features/tools/explorer/commandChoices.ts');
  const leaf = (path: string, type: string, fc = 'ST') => ({ ref: `X/Y.Pos.${path}`, fc, path, type });
  const breaker = commandChoices([leaf('stVal', 'bit string'), leaf('Oper.ctlVal', 'boolean', 'CO')]);
  assert.deepEqual(Array.isArray(breaker) && breaker.map(choice => choice.label), ['Close', 'Open']);
  const single = commandChoices([leaf('stVal', 'boolean'), leaf('Oper.ctlVal', 'boolean', 'CO')]);
  assert.deepEqual(Array.isArray(single) && single.map(choice => choice.label), ['On', 'Off']);
  assert.equal(commandChoices([leaf('Oper.ctlVal', 'integer', 'CO')]), 'number');
  assert.equal(commandChoices([leaf('stVal', 'boolean')]), null);
});
