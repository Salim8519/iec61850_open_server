import assert from 'node:assert/strict';
import test from 'node:test';
import type { EquipmentData } from '../../frontend/src/api/types.ts';
import { halfCommand, halfLabel, hasButtonCommand, hasHalfCommands, twoWayState } from '../../frontend/src/equipment/twoWay.ts';
import { kindInfo, setupItems } from '../../frontend/src/equipment/kindInfo.ts';
import { stateFill } from '../../frontend/src/equipment/stateColors.ts';
import { testButtons } from '../../frontend/src/equipment/testButtons.ts';
import { TWO_WAY_COPY, TWO_WAY_PRESETS } from '../../frontend/src/copy/twoWayButton.ts';
import { readFileSync } from 'node:fs';

const read = (path: string) => readFileSync(new URL(`../../frontend/src/${path}`, import.meta.url), 'utf8');

// Two-way button (ADR-0151): display only; the engine owns commands and the double-point value.
const binding = { ied_id: 'i1', report_ref: null, ref: 'LD0/CSWI1.Pos.stVal' };
const button = (extra: Partial<EquipmentData> = {}): EquipmentData =>
  ({ kind: 'DOUBLE_BUTTON', label: 'Local / Remote', rotation: 0, ...extra });

test('a two-way button names its halves, Off/On when no labels are saved', () => {
  assert.equal(kindInfo('DOUBLE_BUTTON').name, 'Two-way button');
  assert.equal(halfLabel(button(), 'off'), 'Off');
  assert.equal(halfLabel(button(), 'on'), 'On');
  const labelled = button({ off_label: 'Remote', on_label: 'Local' });
  assert.equal(halfLabel(labelled, 'off'), 'Remote');
  assert.equal(halfLabel(labelled, 'on'), 'Local');
});

test('the reported double point presses one half, or none while moving or bad', () => {
  const mapped = button({ state_mapping: { mode: 'direct', source: binding }, off_label: 'Remote', on_label: 'Local' });
  assert.deepEqual(twoWayState(mapped, 2), { half: 'on', text: 'Local', fill: null });
  assert.deepEqual(twoWayState(mapped, 1), { half: 'off', text: 'Remote', fill: null });
  assert.deepEqual(twoWayState(mapped, 0), { half: null, text: 'Moving (00)', fill: 'moving' });
  assert.deepEqual(twoWayState(mapped, 3), { half: null, text: 'Bad state (11)', fill: 'bad' });
  assert.equal(twoWayState(mapped, undefined).text, 'Awaiting state');
  assert.equal(twoWayState(button(), 2).text, 'Not mapped');
  assert.equal(stateFill(mapped, 'Closed', 2, true), 'active');
  assert.equal(stateFill(mapped, 'Open', 1, true), 'inactive');
});

test('a command makes the state optional; without one the state is required', () => {
  assert.deepEqual(setupItems(button()).map(item => [item.label, !!item.optional]),
    [['Button state', false], ['Command', true]]);
  const commanded = button({ control_binding: { ied_id: 'i1', ref: 'LD0/CSWI1.Pos' } });
  assert.deepEqual(setupItems(commanded).map(item => [item.label, !!item.optional]),
    [['Button state', true], ['Command', false]]);
});

test('test buttons use the button words and keep moving and bad for a double point', () => {
  const direct = button({ state_mapping: { mode: 'direct', source: binding }, off_label: 'Out', on_label: 'In' });
  assert.deepEqual(testButtons(direct).map(item => [item.action, item.label]),
    [['off', 'Out'], ['on', 'In'], ['moving', 'Moving'], ['bad', 'Bad state']]);
  const single = button({ state_mapping: { mode: 'single_to_dbpos', source: binding } });
  assert.deepEqual(testButtons(single).map(item => item.action), ['off', 'on']);
});

test('every ready label fits the 12-letter limit the engine checks', () => {
  for (const pair of TWO_WAY_PRESETS) {
    assert.ok(pair.off.length <= 12 && pair.on.length <= 12, `${pair.off}/${pair.on}`);
  }
});

// ADR-0153: a general two-state control, not only switchgear.
test('each half can send its own single command; one double command still serves both', () => {
  const off = { ied_id: 'i1', ref: 'LD0/GGIO1.SPCSO1' };
  const on = { ied_id: 'i1', ref: 'LD0/GGIO1.SPCSO2' };
  const pair = button({ off_control: off, on_control: on });
  assert.ok(hasHalfCommands(pair) && hasButtonCommand(pair));
  assert.deepEqual([halfCommand(pair, 'off'), halfCommand(pair, 'on')], [off, on]);
  const half = button({ on_control: on });
  assert.equal(halfCommand(half, 'off'), null, 'a half without its command sends nothing');
  const double = button({ control_binding: { ied_id: 'i1', ref: 'LD0/CSWI1.Pos' } });
  assert.ok(!hasHalfCommands(double));
  assert.deepEqual(halfCommand(double, 'off'), halfCommand(double, 'on'));
  assert.ok(!hasButtonCommand(button()));
  assert.deepEqual(setupItems(pair).map(item => [item.label, !!item.optional, item.done]),
    [['Button state', true, false], ['Command', false, true]]);
});

test('the two-way button speaks of points and commands, never of breakers or switches', () => {
  assert.equal(kindInfo('DOUBLE_BUTTON').code, 'Two-state control');
  assert.equal(TWO_WAY_COPY.twoPoints('Remote', 'Local'), 'Two single points: Remote and Local');
  assert.equal(TWO_WAY_COPY.halfCommand('Remote'), 'Remote command');
  const words = Object.values(TWO_WAY_COPY).map(item => typeof item === 'function' ? item('X', 'Y') : item).join(' ');
  assert.doesNotMatch(words, /breaker|switchgear|disconnector/i);
  const commands = read('features/diagram/TwoWayCommands.tsx');
  assert.match(commands, /useState<CommandType>\(data\.control_binding && !hasHalfCommands\(data\) \? 'double' : 'pair'\)/,
    'two single commands is the default type');
  assert.match(read('features/diagram/StateMappingEditor.tsx'), /button \? 'contacts' : 'none'/,
    'two single points is the default state connection');
  assert.match(read('features/diagram/ControlMapping.tsx'), /'DOUBLE_BUTTON' \? 'double command'/);
});
