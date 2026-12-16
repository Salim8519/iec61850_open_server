// Serial in the session dialog (TERM-44, TERM-25): the port and line replace the address, the page's
// choices and limits are the engine's own, the line reads as the engine labels it, and a tab that
// waits for its unplugged adapter says so and can stop waiting.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { SERIAL_COPY, sessionAddress, serialLabel, STATE_WORDS } from '../../frontend/src/copy/terminal.ts';

const source = (path: string) => readFileSync(new URL(`../../${path}`, import.meta.url), 'utf8');
const dialog = source('frontend/src/features/tools/terminal/SessionDialog.tsx');
const fields = source('frontend/src/features/tools/terminal/SerialFields.tsx');
const engine = source('engine/internal/terminal/saved/serial.go');

/** The values of one Go choice list, such as Parities = []string{"none", ...}. */
const goList = (name: string) => {
  const found = engine.match(new RegExp(`${name}\\s*=\\s*\\[\\]string\\{([^}]*)\\}`));
  assert.ok(found, `${name} is in saved/serial.go`);
  return [...found[1].matchAll(/"([^"]*)"/g)].map(match => match[1]);
};
const values = (choices: [string, string][]) => choices.map(([value]) => value);

test('the line reads as the engine labels it', () => {
  assert.equal(serialLabel({ protocol: 'serial', serial_port: 'COM3' }), 'COM3 · 9600 8N1');
  assert.equal(serialLabel({ protocol: 'serial', serial_port: 'COM5', baud: 115200, data_bits: 7, parity: 'even', stop_bits: '2' }),
    'COM5 · 115200 7E2');
  assert.equal(serialLabel({ protocol: 'serial', serial_port: 'COM1', parity: 'mark', stop_bits: '1.5' }), 'COM1 · 9600 8M1.5');
  assert.equal(sessionAddress({ protocol: 'serial', serial_port: 'COM3' }), 'COM3 · 9600 8N1');
  assert.match(engine, /return fmt\.Sprintf\("%s · %d %d%s%s", l\.SerialPort, l\.Baud, l\.DataBits, parity, stop\)/);
});

test('the choices and limits are the engine’s own, the default one first', () => {
  assert.deepEqual(values(SERIAL_COPY.parityChoices), goList('Parities'));
  assert.deepEqual(values(SERIAL_COPY.stopBitsChoices), goList('StopBits'));
  assert.deepEqual(values(SERIAL_COPY.flowChoices), goList('Flows'));
  assert.deepEqual(values(SERIAL_COPY.levelChoices), goList('LineLevel'));
  assert.deepEqual(values(SERIAL_COPY.dataBitsChoices), ['8', '7', '6', '5']);
  assert.match(engine, /MinBaud\s*=\s*50\b/);
  assert.match(engine, /MaxBaud\s*=\s*4000000\b/);
  assert.match(engine, /DefaultBaud\s*=\s*9600\b/);
  assert.match(fields, /value=\{String\(draft\.baud \?\? 9600\)\}/, 'the list opens on 9600, the engine default');
  assert.ok(SERIAL_COPY.bauds.includes(9600) && SERIAL_COPY.bauds.every(rate => rate >= 50 && rate <= 4000000));
  assert.match(SERIAL_COPY.baudCustom, /50 to 4000000/, 'Custom… says the engine’s limits');
  assert.ok(!values(SERIAL_COPY.flowChoices).includes('rtscts'), 'hardware flow is not offered: the port library cannot set it');
});

test('serial swaps the address for the port and line', () => {
  assert.match(dialog, /const serial = draft\.protocol === 'serial';/);
  assert.match(dialog, /\{serial \? <SerialFields key="serial" draft=\{draft\} set=\{set\} \/> : <>/);
  assert.match(dialog, /\{!serial && <ChoiceField label=\{DIALOG_COPY\.card\}/, 'no network card for a COM port');
  assert.match(dialog, /fields\.protocol === 'serial' \? NETWORK_KEYS : SERIAL_KEYS\) delete fields\[key\]/);
  assert.match(dialog, /SERIAL_KEYS = \['serial_port', 'usb_serial', 'baud', 'data_bits', 'parity', 'stop_bits', 'flow', 'dtr', 'rts'\]/);
});

test('the port list keeps the adapter’s serial number to find it again', () => {
  assert.match(fields, /set\(\{ serial_port: value, usb_serial: port\?\.serial_number \|\| undefined \}\)/);
  assert.match(fields, /terminalApi\.ports\(\)/);
  assert.match(SERIAL_COPY.adapter('FT232R USB UART', 'A10K1234'), /serial number A10K1234/);
  assert.match(SERIAL_COPY.adapter('USB-SERIAL CH340'), /found again by its port name/);
});

test('a waiting tab says so in words and symbol and can stop waiting', () => {
  assert.deepEqual(STATE_WORDS.waiting, { words: 'Waiting', symbol: '⧖' });
  const bar = source('frontend/src/features/tools/terminal/StatusBar.tsx');
  assert.match(bar, /waiting \? SERIAL_COPY\.stopWaiting : TERMINAL_COPY\.disconnect/);
  const css = source('frontend/src/features/tools/terminal/terminal.css');
  assert.match(css, /\.terminal-tab\[data-state="waiting"\] \{ border-style: dotted;/, 'not by colour alone');
  assert.match(css, /\.terminal-state\[data-state="waiting"\] \{ border-style: dotted;/);
});
