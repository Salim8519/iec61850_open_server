// Known values in the session dialog: typed fields with known values are lists that open on the
// default the engine uses, with Custom… for any other; no choice is labelled "(usual)"; and every
// drop-down in the app is a raised, light blue control that keeps the system arrow (ADR-0155).
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { cardChoices, DIALOG_COPY, portChoices, PROTOCOLS, SERIAL_COPY } from '../../frontend/src/copy/terminal.ts';

const source = (path: string) => readFileSync(new URL(`../../frontend/src/${path}`, import.meta.url), 'utf8');
const dialog = source('features/tools/terminal/SessionDialog.tsx');
const field = source('features/tools/terminal/ChoiceField.tsx');

test('no choice says "(usual)": the default is simply the one already chosen', () => {
  assert.doesNotMatch(source('copy/terminal.ts'), /usual\)/);
});

test('each protocol’s list starts with its own port, and the dialog opens on it', () => {
  for (const protocol of PROTOCOLS.filter(item => item.port)) {
    assert.equal(portChoices(protocol.id)[0][0], String(protocol.port), protocol.id);
  }
  assert.deepEqual(portChoices('telnet').map(([port]) => port), ['23', '2001', '4001', '10001']);
  assert.deepEqual(portChoices('serial'), []);
  assert.match(dialog, /value=\{draft\.portText \|\| usualPort\}/);
  assert.match(dialog, /set=\{port => set\(\{ portText: port\.trim\(\) === usualPort \? '' : port\.trim\(\) \}\)\}/,
    'the protocol’s own port is stored as empty, so changing the protocol follows its port');
});

test('terminal type, speed and keep-alive open on the engine defaults', () => {
  assert.equal(DIALOG_COPY.termChoices[0], 'xterm-256color');
  assert.match(dialog, /value=\{draft\.term \|\| DIALOG_COPY\.termChoices\[0\]\}/);
  assert.ok(SERIAL_COPY.bauds.includes(9600));
  assert.equal(DIALOG_COPY.keepAliveChoices[0][1], 'Off');
});

test('Connect from lists this PC’s addresses after Automatic, never simulated-IED or link-local ones', () => {
  const card = (name: string, ...addresses: [string, boolean][]) => ({ guid: name, name, description: '', status: 'Up', index: 1,
    speed: '', kind: 'ethernet', default_route: false, addresses: addresses.map(([ip, skip]) => ({ ip, prefix: 24, skip_as_source: skip, origin: '' })) });
  assert.deepEqual(cardChoices([card('Ethernet', ['10.10.1.100', false], ['10.10.1.22', true], ['fe80::1', false]),
    card('Wi-Fi', ['169.254.3.4', false], ['192.168.1.20', false])]),
  [['', 'Automatic'], ['10.10.1.100', 'Ethernet · 10.10.1.100'], ['192.168.1.20', 'Wi-Fi · 192.168.1.20']]);
  assert.deepEqual(cardChoices([]), [['', 'Automatic']], 'Automatic stays when the list cannot be read');
});

test('a value not in the list, or Custom…, shows a box to type it', () => {
  assert.match(field, /const custom = picked \|\| !known;/);
  assert.match(field, /<option value=\{CUSTOM\}>\{DIALOG_COPY\.custom\}<\/option>/);
  assert.equal(DIALOG_COPY.custom, 'Custom…');
  assert.match(field, /<label htmlFor=\{id\}>\{label\}<\/label>/, 'the list is named by its label');
});

test('every drop-down is raised and light blue, keeps the system arrow and stays grey when disabled', () => {
  const base = source('styles/base.css');
  assert.match(base, /\nselect \{ background-color: var\(--select-fill\); box-shadow: var\(--shadow-raise\); cursor: pointer; \}/);
  assert.match(base, /select:hover:not\(:disabled\) \{ border-color: var\(--accent\); background-color: var\(--select-fill-hover\); \}/);
  assert.doesNotMatch(base, /appearance:/, 'the system arrow stays: no size or padding changes anywhere');
  assert.ok(base.indexOf('\nselect {') < base.indexOf('select:disabled'), 'the disabled look comes after and wins');
  assert.match(source('styles/tokens.css'), /--select-fill: #eaf1fc;/);
});
