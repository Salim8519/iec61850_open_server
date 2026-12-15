// Terminal socket client (ADR-0154): frames, numbering per connection, resend after a dropped
// socket, continuing after a reload, flow reports. A fake socket stands in for the engine.
import assert from 'node:assert/strict';
import test from 'node:test';
import { decodeFrame, FRAME, inputFrame, pieces } from '../../frontend/src/api/terminalFrames.ts';
import { TerminalLink } from '../../frontend/src/api/terminalSocket.ts';

class FakeSocket {
  readyState = 0;
  sent: Uint8Array[] = [];
  binaryType = '';
  onopen: (() => void) | null = null;
  onmessage: ((event: { data: ArrayBuffer }) => void) | null = null;
  onclose: ((event: { reason: string }) => void) | null = null;
  send(frame: Uint8Array) { this.sent.push(frame); }
  close() { this.readyState = 3; }
  open() { this.readyState = 1; this.onopen?.(); }
  receive(frame: Uint8Array) { this.onmessage?.({ data: frame.buffer.slice(frame.byteOffset, frame.byteOffset + frame.length) as ArrayBuffer }); }
  drop(reason = '') { this.readyState = 3; this.onclose?.({ reason }); }
}

const state = (epoch: number, seq = 0, extra = {}) => {
  const json = new TextEncoder().encode(JSON.stringify({ id: 't1', state: 'connected', epoch, seq, ...extra }));
  return Uint8Array.of(FRAME.state, ...json);
};
const ack = (epoch: number, seq: number) => {
  const frame = new Uint8Array(9); const view = new DataView(frame.buffer);
  frame[0] = FRAME.ack; view.setUint32(1, epoch); view.setUint32(5, seq); return frame;
};
const output = (offset: number, text: string) => {
  const data = new TextEncoder().encode(text); const frame = new Uint8Array(9 + data.length);
  frame[0] = FRAME.output; new DataView(frame.buffer).setBigUint64(1, BigInt(offset)); frame.set(data, 9); return frame;
};
const inputs = (socket: FakeSocket) => socket.sent.filter(frame => frame[0] === FRAME.input)
  .map(frame => { const view = new DataView(frame.buffer, frame.byteOffset); return `${view.getUint32(1)}:${view.getUint32(5)}:${new TextDecoder().decode(frame.subarray(9))}`; });

function harness() {
  const sockets: FakeSocket[] = [];
  const afters: number[] = [];
  const drawn: string[] = [];
  const events = { output: (data: Uint8Array, written: () => void) => { drawn.push(new TextDecoder().decode(data)); written(); },
    state: () => {}, skipped: () => {}, refused: () => {}, link: () => {} };
  const link = new TerminalLink('t1', events, async () => 'again', (_tab, _token, after) => {
    const socket = new FakeSocket(); sockets.push(socket); afters.push(after); return socket as unknown as WebSocket;
  });
  return { link, sockets, afters, drawn };
}

test('typed keys are numbered per connection and resent after a dropped socket', async () => {
  const { link, sockets, afters } = harness();
  link.start('first');
  sockets[0].open();
  sockets[0].receive(state(4));
  link.send(new TextEncoder().encode('a'));
  link.send(new TextEncoder().encode('b'));
  sockets[0].receive(ack(4, 1));
  assert.deepEqual(inputs(sockets[0]), ['4:1:a', '4:2:b']);
  sockets[0].drop();
  await new Promise(resolve => setTimeout(resolve, 300));
  sockets[1].open();
  assert.deepEqual(inputs(sockets[1]), ['4:2:b'], 'only the unacknowledged key is sent again, with its number');
  assert.equal(afters[1], 0);
  link.stop();
});

test('a reloaded page continues after the last number the engine took', () => {
  const { link, sockets } = harness();
  link.start('token');
  sockets[0].open();
  sockets[0].receive(state(2, 17));
  link.send(new TextEncoder().encode('q'));
  assert.deepEqual(inputs(sockets[0]), ['2:18:q']);
  sockets[0].receive(state(3, 0));  // a new connection starts again at 1
  link.send(new TextEncoder().encode('x'));
  assert.deepEqual(inputs(sockets[0]).at(-1), '3:1:x');
  link.stop();
});

test('output is drawn once and reported drawn; a reconnect resumes after it', async () => {
  const { link, sockets, afters, drawn } = harness();
  link.start('token');
  sockets[0].open();
  sockets[0].receive(output(0, 'hello'));
  sockets[0].receive(output(0, 'hello world'));  // overlap after a resend: only the new part is drawn
  assert.deepEqual(drawn, ['hello', ' world']);
  await new Promise(resolve => setTimeout(resolve, 30));
  const flows = sockets[0].sent.filter(frame => frame[0] === FRAME.flow)
    .map(frame => Number(new DataView(frame.buffer, frame.byteOffset).getBigUint64(1)));
  assert.equal(flows.at(-1), 11);
  sockets[0].drop();
  await new Promise(resolve => setTimeout(resolve, 300));
  assert.equal(afters[1], 11);
  link.stop();
});

test('a tab opened in another window is not taken back by itself', async () => {
  const { link, sockets } = harness();
  link.start('token');
  sockets[0].open();
  sockets[0].drop('opened elsewhere');
  await new Promise(resolve => setTimeout(resolve, 300));
  assert.equal(sockets.length, 1);
  link.stop();
});

test('frames decode and a paste is cut into pieces without splitting a character', () => {
  const frame = inputFrame(1, 2, new TextEncoder().encode('ok'));
  assert.equal(frame[0], FRAME.input);
  assert.deepEqual(decodeFrame(ack(7, 9).buffer as ArrayBuffer), { type: 'ack', epoch: 7, seq: 9 });
  assert.equal(decodeFrame(Uint8Array.of(0x7f).buffer as ArrayBuffer).type, 'unknown');
  const text = new TextEncoder().encode('é'.repeat(10));
  const parts = pieces(text, 5);
  assert.ok(parts.every(part => new TextDecoder('utf-8', { fatal: true }).decode(part)));
  assert.equal(parts.reduce((total, part) => total + part.length, 0), text.length);
});
