// SSH questions on the page (TERM-40, TERM-41): the answer frame carries the question id and
// nothing else the user did not choose; a changed host key focuses Don't connect; typed secrets
// are cleared from the page after sending and never logged.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { controlFrame, decodeFrame, FRAME } from '../../frontend/src/api/terminalFrames.ts';

const read = (path: string) => readFileSync(new URL(`../../frontend/src/features/tools/terminal/${path}`, import.meta.url), 'utf8');

test('an answer is one control frame with the question id', () => {
  const frame = controlFrame({ op: 'answer', id: 7, choice: 'send', answers: ['pw'], remember: true });
  assert.equal(frame[0], FRAME.control);
  assert.deepEqual(JSON.parse(new TextDecoder().decode(frame.subarray(1))),
    { op: 'answer', id: 7, choice: 'send', answers: ['pw'], remember: true });
});

test('state frames carry the question, the link detail and the countdown', () => {
  const info = { id: 't1', name: 'Bay 1', protocol: 'ssh', address: 'admin@10.0.0.2:22', state: 'connecting', reason: '',
    words: '', epoch: 1, view_only: false, attached: true, retry_at: 0, detail: { text: '', weak: false },
    ask: { id: 3, kind: 'hostkey_changed', title: '', fingerprint: 'SHA256:new', known: ['ssh-ed25519 SHA256:old'] } };
  const body = new TextEncoder().encode(JSON.stringify(info));
  const frame = new Uint8Array(body.length + 1);
  frame[0] = FRAME.state;
  frame.set(body, 1);
  const decoded = decodeFrame(frame.buffer);
  assert.equal(decoded.type, 'state');
  if (decoded.type === 'state') assert.deepEqual(decoded.info.ask?.known, ['ssh-ed25519 SHA256:old']);
});

test("a changed key focuses Don't connect; a new key focuses Trust", () => {
  const source = read('HostKeyPrompt.tsx');
  assert.match(source, /className="primary" disabled=\{busy\} autoFocus data-autofocus onClick=\{\(\) => pick\('cancel'\)\}>\{ASK_COPY\.dontConnect\}/);
  assert.match(source, /autoFocus data-autofocus onClick=\{\(\) => pick\('trust'\)\}/);
  assert.match(source, /close=\{\(\) => pick\('cancel'\)\}/, 'Escape answers Cancel');
});

test('typed secrets are cleared after sending and never logged', () => {
  const source = read('SecretPrompt.tsx');
  assert.match(source, /setAnswers\(prompts\.map\(\(\) => ''\)\)/);
  assert.doesNotMatch(source, /console\./);
  assert.match(source, /remember: remember && !!question\.can_remember/, 'Remember only where offered');
  assert.match(read('TerminalView.tsx'), /key=\{ask\.id\}/, 'a new question gets a fresh prompt');
});

test('a pop-up gives the keys to its marked control, not to the X', () => {
  const dialog = readFileSync(new URL('../../frontend/src/ui/PopupDialog.tsx', import.meta.url), 'utf8');
  assert.match(dialog, /showModal\(\);[\s\S]*querySelector<HTMLElement>\('\[data-autofocus\]'\)\?\.focus\(\)/);
  assert.match(read('SecretPrompt.tsx'), /data-autofocus=\{index === 0 \|\| undefined\}/, 'typing goes to the password box');
});
