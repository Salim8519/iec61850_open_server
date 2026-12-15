// Terminal frames (ADR-0154, docs/architecture/terminal.md): byte 0 is the type, integers are
// big-endian unsigned. Pure encode/decode, shared by the socket client and its tests.

export const FRAME = {
  output: 0x01, state: 0x02, ack: 0x03, skipped: 0x04, refused: 0x05,
  input: 0x11, resize: 0x12, flow: 0x13, control: 0x14,
} as const;

/** A question the engine asks while connecting: a host key to trust or something to type. */
export type Question = {
  id: number; kind: 'hostkey_new' | 'hostkey_changed' | 'secret'; title: string; text?: string;
  key_type?: string; fingerprint?: string; known?: string[];
  prompts?: { text: string; echo: boolean }[]; can_remember?: boolean;
};

/** A tab as the engine reports it (STATE frames and GET /terminal/tabs). */
export type TabInfo = {
  id: string; name: string; protocol: string; address: string;
  state: 'connecting' | 'connected' | 'closed' | 'failed' | 'waiting'; reason: string; words: string;
  epoch: number; seq?: number; view_only: boolean; attached: boolean;
  ask?: Question | null; detail?: { text: string; weak: boolean };
  retry_at?: number;  // Unix ms of the automatic reconnect counting down
};

export type EngineFrame =
  | { type: 'output'; offset: number; data: Uint8Array }
  | { type: 'state'; info: TabInfo }
  | { type: 'ack'; epoch: number; seq: number }
  | { type: 'skipped'; count: number }
  | { type: 'refused'; epoch: number; seq: number; reason: string }
  | { type: 'unknown' };

export type Control =
  | { op: 'disconnect' | 'reconnect' | 'view_only' | 'break'; on?: boolean }
  | { op: 'answer'; id: number; choice: 'trust' | 'once' | 'replace' | 'send' | 'cancel'; answers?: string[]; remember?: boolean };

const u64 = (view: DataView, at: number) => Number(view.getBigUint64(at));

/** One engine frame; an unknown or short frame is { type: 'unknown' } and is ignored. */
export function decodeFrame(buffer: ArrayBuffer): EngineFrame {
  const bytes = new Uint8Array(buffer);
  const view = new DataView(buffer);
  const type = bytes[0];
  if (type === FRAME.output && bytes.length >= 9) return { type: 'output', offset: u64(view, 1), data: bytes.subarray(9) };
  if (type === FRAME.state && bytes.length > 1) {
    try { return { type: 'state', info: JSON.parse(new TextDecoder().decode(bytes.subarray(1))) as TabInfo }; }
    catch { return { type: 'unknown' }; }
  }
  if (type === FRAME.ack && bytes.length === 9) return { type: 'ack', epoch: view.getUint32(1), seq: view.getUint32(5) };
  if (type === FRAME.skipped && bytes.length === 9) return { type: 'skipped', count: u64(view, 1) };
  if (type === FRAME.refused && bytes.length >= 9) {
    return { type: 'refused', epoch: view.getUint32(1), seq: view.getUint32(5),
      reason: new TextDecoder().decode(bytes.subarray(9)) };
  }
  return { type: 'unknown' };
}

export function inputFrame(epoch: number, seq: number, data: Uint8Array): Uint8Array {
  const frame = new Uint8Array(9 + data.length);
  const view = new DataView(frame.buffer);
  frame[0] = FRAME.input;
  view.setUint32(1, epoch);
  view.setUint32(5, seq);
  frame.set(data, 9);
  return frame;
}

export function resizeFrame(cols: number, rows: number): Uint8Array {
  const frame = new Uint8Array(5);
  const view = new DataView(frame.buffer);
  frame[0] = FRAME.resize;
  view.setUint16(1, Math.max(1, Math.min(cols, 65535)));
  view.setUint16(3, Math.max(1, Math.min(rows, 65535)));
  return frame;
}

export function flowFrame(drawn: number): Uint8Array {
  const frame = new Uint8Array(9);
  frame[0] = FRAME.flow;
  new DataView(frame.buffer).setBigUint64(1, BigInt(drawn));
  return frame;
}

export function controlFrame(control: Control): Uint8Array {
  const json = new TextEncoder().encode(JSON.stringify(control));
  const frame = new Uint8Array(1 + json.length);
  frame[0] = FRAME.control;
  frame.set(json, 1);
  return frame;
}

/** The engine takes at most 64 KB of input per frame; a paste is sent in pieces this size. */
export const INPUT_PIECE = 16 * 1024;

/** Splits text bytes into input pieces, never inside a UTF-8 character. */
export function pieces(data: Uint8Array, size = INPUT_PIECE): Uint8Array[] {
  const out: Uint8Array[] = [];
  let start = 0;
  while (start < data.length) {
    let end = Math.min(start + size, data.length);
    while (end < data.length && end > start + 1 && (data[end] & 0xc0) === 0x80) end--;
    out.push(data.subarray(start, end));
    start = end;
  }
  return out;
}
