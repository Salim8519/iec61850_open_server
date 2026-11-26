import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { hint } from '../../frontend/src/copy/hints.ts';

const read = (path: string) => readFileSync(new URL(`../../frontend/src/${path}`, import.meta.url), 'utf8');

test('hints never disable switching and always name their source', () => {
  const box = read('features/diagram/SwitchHints.tsx');
  const sheet = read('features/diagram/EquipmentSheet.tsx');
  assert.doesNotMatch(box, /disabled/, 'the hint box has no way to block a command');
  const operate = sheet.slice(sheet.indexOf('<h3>{TEST_COPY.operateTitle}'), sheet.indexOf('<SwitchHints'));
  assert.match(operate, /<SwitchOperate /, 'the Operate area holds Open and Close (ADR-0108)');
  // The two buttons name their action through words(): Open/Close for a switch, the halves' words
  // for a two-way button (ADR-0151). Besides busy and a held selection, only a two-way button half
  // without its own single command (ADR-0153) is disabled; a hint never disables one.
  const operateSource = read('features/diagram/SwitchOperate.tsx').replace(/\s+/g, ' ');
  assert.match(operateSource, /open: 'Open', close: 'Close'/, 'a switch still says Open and Close');
  assert.match(operateSource, /\(\[first, second\] as Action\[\]\)\.map\(action => <button /,
    'Open and Close are both in the Operate area');
  assert.match(operateSource, /disabled=\{busy \|\| held \|\| missing\(action\)\}/,
    'only busy, a held selection or a missing half command disables a button, never a hint');
  assert.match(operateSource, /const missing = \(action: Action\) => button && hasHalfCommands\(node\.data\) && !commandOf\(action\);/,
    'only a two-way button half without its command counts as missing');
  assert.match(box, /<Hint id="switch\.hints"/);
  assert.match(hint('switch.hints'), /not from the IED/);
  assert.match(hint('switch.hints'), /never blocks/);
});
