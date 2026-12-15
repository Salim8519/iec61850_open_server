import {
  controlFrame, decodeFrame, flowFrame, inputFrame, pieces, resizeFrame, type Control, type TabInfo,
} from './terminalFrames.ts';

// One tab's socket (ADR-0154). The engine keeps the session; this only carries frames. Input is
// numbered per connection epoch and kept until acknowledged, so a dropped socket resends it and
// the engine writes each piece once. Output is reported drawn (FLOW) after the terminal wrote it.

export type LinkStatus = 'opening' | 'open' | 'retrying' | 'elsewhere' | 'gone';

export type LinkEvents = {
  /** Draw data, then call written() so the engine may send more. */
  output: (data: Uint8Array, written: () => void) => void;
  state: (info: TabInfo) => void;
  skipped: (count: number) => void;
  refused: (reason: string) => void;
  link: (status: LinkStatus, words?: string) => void;
};

/** A fresh one-time token for the socket, or null when the tab no longer exists. */
export type Grant = () => Promise<string | null>;

/** Opens the tab's socket; tests pass a fake. */
export type Opener = (tab: string, token: string, after: number) => WebSocket;

const OPEN = 1;  // WebSocket.OPEN
const FLOW_EVERY_MS = 16;
const FLOW_BYTES = 32 * 1024;
const MAX_WAITING = 1024 * 1024;
const RETRY_MS = [250, 500, 1000, 2000, 5000];

export function socketURL(location: { protocol: string; host: string }, tab: string, token: string, after: number) {
  const scheme = location.protocol === 'https:' ? 'wss' : 'ws';
  const query = new URLSearchParams({ tab, token, after: String(after) });
  return `${scheme}://${location.host}/api/v1/terminal/socket?${query}`;
}

export class TerminalLink {
  private socket: WebSocket | null = null;
  private epoch = -1;
  private seq = 0;
  private waiting: { seq: number; data: Uint8Array }[] = [];
  private received = 0;
  private drawn = 0;
  private flowSent = 0;
  private flowTimer: ReturnType<typeof setTimeout> | null = null;
  private size: [number, number] | null = null;
  private retries = 0;
  private stopped = false;
  private readonly tab: string;
  private readonly events: LinkEvents;
  private readonly grant: Grant;
  private readonly open: Opener;

  constructor(tab: string, events: LinkEvents, grant: Grant,
    open: Opener = (tab, token, after) => new WebSocket(socketURL(window.location, tab, token, after))) {
    this.tab = tab; this.events = events; this.grant = grant; this.open = open;
  }

  /** Opens the socket with a token from POST /tabs or /attach; output replays from the start. */
  start(token: string) { this.connect(token); }

  /** Takes the tab back from another window: what was typed here and not acknowledged is
   *  dropped (the other window may have typed since), never sent late. */
  takeBack(token: string) {
    if (this.waiting.length > 0) this.events.refused('not_sent');
    this.waiting = [];
    this.connect(token);
  }

  /** Sends typed or pasted bytes in numbered pieces; false when too much is already waiting. */
  send(data: Uint8Array): boolean {
    if (this.stopped || data.length === 0) return true;
    const queued = this.waiting.reduce((total, item) => total + item.data.length, 0);
    if (queued + data.length > MAX_WAITING) return false;
    for (const piece of pieces(data)) {
      const item = { seq: ++this.seq, data: piece.slice() };
      this.waiting.push(item);
      this.write(inputFrame(this.epoch, item.seq, item.data));
    }
    return true;
  }

  resize(cols: number, rows: number) {
    this.size = [cols, rows];
    this.write(resizeFrame(cols, rows));
  }

  control(control: Control) { this.write(controlFrame(control)); }

  /** Stops for good (the tab was closed or the view went away). */
  stop() {
    this.stopped = true;
    if (this.flowTimer) clearTimeout(this.flowTimer);
    this.socket?.close(1000);
    this.socket = null;
  }

  /** Bytes typed but not yet acknowledged by the engine. */
  get unacknowledged() { return this.waiting.length; }

  private connect(token: string) {
    if (this.stopped) return;
    this.events.link('opening');
    const socket = this.open(this.tab, token, this.received);
    socket.binaryType = 'arraybuffer';
    this.socket = socket;
    socket.onopen = () => {
      if (this.socket !== socket) return;
      this.retries = 0;
      this.events.link('open');
      if (this.size) socket.send(resizeFrame(...this.size));
      // The engine acknowledges a resend without writing it twice (TERM-30).
      for (const item of this.waiting) socket.send(inputFrame(this.epoch, item.seq, item.data));
    };
    socket.onmessage = event => { if (this.socket === socket) this.take(event.data as ArrayBuffer); };
    socket.onclose = event => {
      if (this.socket !== socket || this.stopped) return;
      this.socket = null;
      if (event.reason === 'opened elsewhere') { this.events.link('elsewhere'); return; }
      void this.retry();
    };
  }

  private async retry() {
    this.events.link('retrying');
    const wait = RETRY_MS[Math.min(this.retries++, RETRY_MS.length - 1)];
    await new Promise(resolve => setTimeout(resolve, wait));
    if (this.stopped) return;
    let token: string | null;
    try { token = await this.grant(); } catch { void this.retry(); return; }
    if (token === null) { this.stopped = true; this.events.link('gone'); return; }
    this.connect(token);
  }

  private take(buffer: ArrayBuffer) {
    const frame = decodeFrame(buffer);
    switch (frame.type) {
      case 'output': return this.output(frame.offset, frame.data);
      case 'state':
        if (frame.info.epoch !== this.epoch) {  // a new connection: earlier input can never be sent
          if (this.waiting.length > 0 && this.epoch >= 0) this.events.refused('not_sent');
          this.epoch = frame.info.epoch;
          this.seq = 0;
          this.waiting = [];
        }
        // A reloaded page (or one taking the tab back) continues after the last number the engine
        // took; reusing a number would make a new key look like a resend and it would be dropped.
        this.seq = Math.max(this.seq, frame.info.seq ?? 0);
        return this.events.state(frame.info);
      case 'ack':
        if (frame.epoch === this.epoch) this.waiting = this.waiting.filter(item => item.seq > frame.seq);
        return;
      case 'refused':
        this.waiting = this.waiting.filter(item => !(frame.epoch === this.epoch && item.seq === frame.seq));
        return this.events.refused(frame.reason);
      case 'skipped': return this.events.skipped(frame.count);
    }
  }

  private output(offset: number, data: Uint8Array) {
    const end = offset + data.length;
    if (end <= this.received) return;  // already drawn before a reconnect
    const fresh = offset < this.received ? data.subarray(this.received - offset) : data;
    this.received = end;
    this.events.output(fresh, () => {
      this.drawn = Math.max(this.drawn, end);
      this.flow();
    });
  }

  private flow() {
    if (this.drawn - this.flowSent >= FLOW_BYTES) { this.sendFlow(); return; }
    this.flowTimer ??= setTimeout(() => this.sendFlow(), FLOW_EVERY_MS);
  }

  private sendFlow() {
    if (this.flowTimer) { clearTimeout(this.flowTimer); this.flowTimer = null; }
    if (this.drawn <= this.flowSent) return;
    this.flowSent = this.drawn;
    this.write(flowFrame(this.drawn));
  }

  private write(frame: Uint8Array) {
    if (this.socket?.readyState === OPEN) this.socket.send(frame);
  }
}
