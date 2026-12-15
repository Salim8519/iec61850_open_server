import { FitAddon } from '@xterm/addon-fit';
import { SearchAddon } from '@xterm/addon-search';
import { WebglAddon } from '@xterm/addon-webgl';
import { Terminal } from '@xterm/xterm';
import '@xterm/xterm/css/xterm.css';
import type { Palette } from './terminalTheme';

// The xterm.js screen of one tab (a lazy chunk: loaded when the Terminal opens). It draws output,
// turns keys into bytes and owns the terminal's own shortcuts; it knows nothing of sockets.

export type ScreenHooks = {
  /** Bytes the user typed (UTF-8) or a mouse report. */
  input: (data: Uint8Array) => void;
  resize: (cols: number, rows: number) => void;
  /** Text to paste: every paste goes through the page's paste check first (TERM-34). */
  paste: (text: string) => void;
  /** Ctrl+Shift+F. */
  find: () => void;
  /** Right-click: the page's own menu at this point (it never pastes by itself). */
  menu: (x: number, y: number) => void;
};

const encoder = new TextEncoder();
const FONT = '"Cascadia Mono", Consolas, "DejaVu Sans Mono", "Courier New", monospace';

export class Screen {
  readonly term: Terminal;
  private readonly fitter = new FitAddon();
  private readonly search = new SearchAddon();
  private webgl: WebglAddon | null = null;
  private readonly observer: ResizeObserver;
  private frame = 0;

  constructor(host: HTMLElement, palette: Palette, fontSize: number, hooks: ScreenHooks) {
    this.term = new Terminal({
      theme: palette, fontFamily: FONT, fontSize, lineHeight: 1.15, scrollback: 10000, cursorBlink: true,
      minimumContrastRatio: 4.5, rightClickSelectsWord: false, allowProposedApi: false, convertEol: false,
      customGlyphs: true, rescaleOverlappingGlyphs: true,
    });
    this.term.loadAddon(this.fitter);
    this.term.loadAddon(this.search);
    this.term.open(host);
    try {
      const webgl = new WebglAddon();
      webgl.onContextLoss(() => { webgl.dispose(); this.webgl = null; });  // the DOM renderer takes over
      this.term.loadAddon(webgl);
      this.webgl = webgl;
    } catch { this.webgl = null; }
    this.term.onData(data => hooks.input(encoder.encode(data)));
    this.term.onBinary(data => hooks.input(Uint8Array.from(data, char => char.charCodeAt(0) & 0xff)));
    this.term.onResize(({ cols, rows }) => hooks.resize(cols, rows));
    this.term.attachCustomKeyEventHandler(event => this.key(event, hooks));
    // Every paste (Ctrl+V, Shift+Insert, the browser's menu) comes here first, never straight to xterm.
    host.addEventListener('paste', event => {
      event.preventDefault();
      event.stopImmediatePropagation();
      hooks.paste(event.clipboardData?.getData('text/plain') ?? '');
    }, true);
    host.addEventListener('contextmenu', event => { event.preventDefault(); hooks.menu(event.clientX, event.clientY); });
    this.observer = new ResizeObserver(() => this.fitSoon());
    this.observer.observe(host);
    this.fitSoon();
  }

  /** Ctrl+Shift+C copies, Ctrl+Shift+V pastes, Ctrl+Shift+F finds; every other key goes to the device. */
  private key(event: KeyboardEvent, hooks: ScreenHooks): boolean {
    if (event.type !== 'keydown' || !event.ctrlKey || !event.shiftKey || event.altKey) return true;
    const key = event.key.toLowerCase();
    if (key === 'c') { event.preventDefault(); void this.copySelection(); return false; }
    if (key === 'v') { event.preventDefault(); void navigator.clipboard?.readText().then(hooks.paste, () => {}); return false; }
    if (key === 'f') { event.preventDefault(); hooks.find(); return false; }
    return true;
  }

  write(data: Uint8Array | string, done?: () => void) { this.term.write(data, done); }

  /** A line of the page's own (not device output), set apart in bold. */
  note(text: string) { this.term.write(`\r\n\x1b[1m${text}\x1b[0m\r\n`); }

  pasteNow(text: string) { this.term.paste(text); }

  async copySelection() {
    if (this.term.hasSelection()) await navigator.clipboard?.writeText(this.term.getSelection()).catch(() => {});
  }

  /** The whole scrollback as text, for Copy all. */
  allText(): string {
    const buffer = this.term.buffer.active;
    const lines: string[] = [];
    for (let row = 0; row < buffer.length; row++) lines.push(buffer.getLine(row)?.translateToString(true) ?? '');
    while (lines.length && lines[lines.length - 1] === '') lines.pop();
    return lines.join('\r\n');
  }

  find(text: string, back = false): boolean {
    const options = { caseSensitive: false, decorations: {
      matchBackground: '#7A5A00', activeMatchBackground: '#B8860B', matchOverviewRuler: '#B8860B', activeMatchColorOverviewRuler: '#FFD54A',
    } };
    return back ? this.search.findPrevious(text, options) : this.search.findNext(text, options);
  }

  endFind() { this.search.clearDecorations(); this.term.clearSelection(); }

  setLook(palette: Palette, fontSize: number) {
    this.term.options.theme = palette;
    if (this.term.options.fontSize !== fontSize) { this.term.options.fontSize = fontSize; this.fitSoon(); }
  }

  focus() { this.term.focus(); }

  clear() { this.term.clear(); }

  fitSoon() {
    cancelAnimationFrame(this.frame);
    this.frame = requestAnimationFrame(() => {
      const host = this.term.element?.parentElement;
      if (!host || host.clientWidth === 0 || host.clientHeight === 0) return;  // hidden: keep the size
      try { this.fitter.fit(); } catch { /* not measurable yet */ }
    });
  }

  get renderer() { return this.webgl ? 'webgl' : 'dom'; }

  dispose() {
    cancelAnimationFrame(this.frame);
    this.observer.disconnect();
    this.term.dispose();
  }
}
