// Terminal colours (TERM-07): dark high contrast by default, light as a choice, forced colours.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { CONTRAST_FLOOR, contrast, forcedPalette, TEXT_COLOURS, THEMES } from '../../frontend/src/features/tools/terminal/terminalTheme.ts';

test('terminal colours meet their contrast floors', () => {
  for (const name of ['dark', 'light'] as const) {
    const theme = THEMES[name];
    for (const key of TEXT_COLOURS) {
      const ratio = contrast(theme[key], theme.background);
      assert.ok(ratio >= CONTRAST_FLOOR[name], `${name} ${key} is ${ratio.toFixed(2)}:1`);
    }
  }
  assert.equal(THEMES.dark.background, '#0B0F14');
  const forced = forcedPalette(THEMES.dark, '#000000', '#FFFFFF');
  assert.equal(forced.red, '#FFFFFF');
  assert.equal(forced.background, '#000000');
  const look = readFileSync(new URL('../../frontend/src/features/tools/terminal/useTerminalLook.ts', import.meta.url), 'utf8');
  assert.match(look, /matchMedia\('\(forced-colors: active\)'\)/);
  assert.match(look, /THEMES\[stored\.light \? 'light' : 'dark'\]/, 'dark unless light was chosen');
});
