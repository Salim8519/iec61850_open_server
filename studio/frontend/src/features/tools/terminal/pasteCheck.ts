// What a paste holds before it reaches a live device (TERM-34): text with a line break runs
// commands, so it is shown first; control characters are named. Pure, shared with the tests.

export type PasteReport = { lines: number; ask: boolean; control: boolean; preview: string[] };

const CONTROL = /[\u0000-\u0008\u000b\u000c\u000e-\u001f\u007f]/;

export function checkPaste(text: string): PasteReport {
  const parts = text.split(/\r\n|\r|\n/);
  const ask = parts.length > 1;
  const lines = parts[parts.length - 1] === '' ? parts.length - 1 : parts.length;
  return { lines: Math.max(lines, text ? 1 : 0), ask, control: CONTROL.test(text), preview: parts.slice(0, 12) };
}
