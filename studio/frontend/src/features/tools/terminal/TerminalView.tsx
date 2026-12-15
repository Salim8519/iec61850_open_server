import { useEffect, useRef, useState } from 'react';
import { attachToken } from '../../../api/terminal';
import type { Control, Question, TabInfo } from '../../../api/terminalFrames';
import { TerminalLink, type LinkStatus } from '../../../api/terminalSocket';
import { REFUSED_WORDS, TERMINAL_COPY } from '../../../copy/terminal';
import { FindBar } from './FindBar';
import { HostKeyPrompt, type Reply } from './HostKeyPrompt';
import { SecretPrompt } from './SecretPrompt';
import { ScreenMenu } from './ScreenMenu';
import type { Screen } from './terminalScreen';
import type { Palette } from './terminalTheme';

/** What the status bar and the tool can do with one tab's screen. */
export type ViewHandle = {
  focus: () => void; find: () => void; clear: () => void; copyAll: () => void;
  control: (control: Control) => void; showHere: () => void;
};

export type Look = { palette: Palette; fontSize: number };

// A token from POST /tabs is good once; the first view of the tab takes it, later ones attach.
const fresh = new Map<string, string>();
export const offerToken = (tab: string, token: string) => fresh.set(tab, token);
const takeToken = async (tab: string) => {
  const token = fresh.get(tab);
  fresh.delete(tab);
  return token ?? attachToken(tab);
};

const ended = (info: TabInfo | null) => info?.state === 'closed' || info?.state === 'failed';
const reconnectKey = (data: Uint8Array) => data.length === 1 && (data[0] === 13 || data[0] === 0x72 || data[0] === 0x52);

/** One tab's terminal: the screen, its socket, and the lines the page adds (ends, refusals). */
export function TerminalView({ tab, active, look, onInfo, onLink, register, askPaste }: {
  tab: TabInfo; active: boolean; look: Look;
  onInfo: (info: TabInfo) => void; onLink: (tab: string, status: LinkStatus) => void;
  register: (tab: string, handle: ViewHandle | null) => void;
  askPaste: (text: string, send: () => void) => void;
}) {
  const host = useRef<HTMLDivElement>(null);
  const screenRef = useRef<Screen | null>(null);
  const linkRef = useRef<TerminalLink | null>(null);
  const hooks = useRef({ onInfo, onLink, askPaste });
  hooks.current = { onInfo, onLink, askPaste };
  const [finding, setFinding] = useState(false);
  const [menu, setMenu] = useState<{ x: number; y: number } | null>(null);
  const [loaded, setLoaded] = useState(false);
  const [ask, setAsk] = useState<Question | null>(null);

  useEffect(() => {
    let alive = true;
    let info: TabInfo | null = tab;
    let lastRefusal = 0;
    let screen: Screen | null = null;
    let link: TerminalLink | null = null;
    const id = tab.id;
    void import('./terminalScreen').then(({ Screen }) => {
      if (!alive || !host.current) return;
      screen = new Screen(host.current, look.palette, look.fontSize, {
        input: data => {
          if (ended(info) && reconnectKey(data)) { link?.control({ op: 'reconnect' }); return; }
          if (link && !link.send(data)) screen?.note(TERMINAL_COPY.tooMuchTyped);
        },
        resize: (cols, rows) => link?.resize(cols, rows),
        paste: text => hooks.current.askPaste(text, () => screen?.pasteNow(text)),
        find: () => setFinding(true),
        menu: (x, y) => setMenu({ x, y }),
      });
      link = new TerminalLink(id, {
        output: (data, written) => screen?.write(data, written),
        state: next => {
          const before = info;
          info = next;
          hooks.current.onInfo(next);
          setAsk(next.ask ?? null);
          if (ended(next) && !ended(before)) screen?.note(`── ${next.words || next.state} ── ${TERMINAL_COPY.reconnectHint}`);
          if (next.retry_at && next.retry_at !== before?.retry_at) screen?.note(`[${TERMINAL_COPY.retryNote}]`);
          if (next.state === 'connecting' && before?.state !== 'connecting') screen?.note(`Connecting to ${next.address}…`);
        },
        skipped: count => screen?.note(TERMINAL_COPY.skipped(count)),
        refused: reason => {
          if (Date.now() - lastRefusal < 1500) return;  // one line for a burst of keys
          lastRefusal = Date.now();
          screen?.note(`[${REFUSED_WORDS[reason] ?? reason}]`);
        },
        link: status => hooks.current.onLink(id, status),
      }, () => attachToken(id));
      screenRef.current = screen;
      linkRef.current = link;
      link.resize(screen.term.cols, screen.term.rows);
      const started = link;
      void takeToken(id).then(token => {
        if (!alive) return;
        if (token) started.start(token); else hooks.current.onLink(id, 'gone');
      }, () => { if (alive) hooks.current.onLink(id, 'retrying'); });
      register(id, {
        focus: () => screen?.focus(),
        find: () => setFinding(true),
        clear: () => screen?.clear(),
        copyAll: () => { if (screen) void navigator.clipboard?.writeText(screen.allText()).catch(() => {}); },
        control: control => link?.control(control),
        showHere: () => { void attachToken(id).then(token => { if (token && alive) started.takeBack(token); }); },
      });
      setLoaded(true);
    });
    return () => {
      alive = false;
      link?.stop();
      screen?.dispose();
      screenRef.current = null;
      linkRef.current = null;
      register(id, null);
    };
    // The screen lives as long as the tab; look and focus are applied by the effects below.
  }, [tab.id]);

  const answerAsk = (question: Question, answer: Reply) => linkRef.current?.control({ op: 'answer', id: question.id, ...answer });
  useEffect(() => { screenRef.current?.setLook(look.palette, look.fontSize); }, [look, loaded]);
  useEffect(() => { if (!ask && active) screenRef.current?.focus(); }, [ask, active]);  // back to typing after a question
  useEffect(() => {
    if (!active || !screenRef.current) return;
    screenRef.current.fitSoon();
    screenRef.current.focus();
  }, [active, loaded]);

  return <div className={`terminal-view${active ? ' active' : ''}`} aria-hidden={!active} data-tab={tab.id}>
    <div className="terminal-screen" ref={host} style={{ background: look.palette.background }} />
    {!loaded && <p className="terminal-waiting">{TERMINAL_COPY.waiting}</p>}
    {finding && screenRef.current && <FindBar screen={screenRef.current}
      close={() => { setFinding(false); screenRef.current?.endFind(); screenRef.current?.focus(); }} />}
    {ask && active && (ask.kind === 'secret'
      ? <SecretPrompt key={ask.id} question={ask} target={tab.address} reply={answer => answerAsk(ask, answer)} />
      : <HostKeyPrompt key={ask.id} question={ask} target={tab.address} reply={answer => answerAsk(ask, answer)} />)}
    {menu && screenRef.current && <ScreenMenu at={menu} screen={screenRef.current} close={() => setMenu(null)}
      find={() => setFinding(true)} paste={text => hooks.current.askPaste(text, () => screenRef.current?.pasteNow(text))} />}
  </div>;
}
