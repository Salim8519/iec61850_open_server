import { Copy, Eye, Maximize2, Moon, RefreshCw, Search, ShieldAlert, Sun, Unplug, Zap } from 'lucide-react';
import { useEffect, useState } from 'react';
import type { TabInfo } from '../../../api/terminalFrames';
import type { LinkStatus } from '../../../api/terminalSocket';
import { ASK_COPY, protocolBadge, SERIAL_COPY, STATE_WORDS, TERMINAL_COPY } from '../../../copy/terminal';
import type { ViewHandle } from './TerminalView';

/** The slim bar under the terminal (TERM-03): state in words and symbol, protocol and address, the
 *  reason of an end, the socket's own trouble, and the session's actions. */
export function StatusBar({ tab, link, view, dark, setDark, full, setFull }: {
  tab: TabInfo | null; link: LinkStatus | undefined; view: ViewHandle | undefined;
  dark: boolean; setDark: (dark: boolean) => void; full: boolean; setFull: (on: boolean) => void;
}) {
  if (!tab) return <div className="terminal-status"><span className="muted">{TERMINAL_COPY.noTabs}</span></div>;
  const state = STATE_WORDS[tab.state] ?? STATE_WORDS.closed;
  const waiting = tab.state === 'waiting';
  const live = tab.state === 'connected' || tab.state === 'connecting' || waiting;
  const breaks = tab.protocol !== 'tcp';
  const trouble = link === 'retrying' ? TERMINAL_COPY.linkRetrying : link === 'elsewhere' ? TERMINAL_COPY.linkElsewhere
    : link === 'gone' ? TERMINAL_COPY.linkGone : '';
  return <div className="terminal-status" role="status">
    <span className="terminal-state" data-state={tab.state}><span aria-hidden>{state.symbol}</span> {state.words}</span>
    <span className="protocol-badge" data-protocol={tab.protocol}>{protocolBadge(tab.protocol)}</span>
    <span className="terminal-address">{tab.address}</span>
    {tab.state !== 'connected' && tab.words && <span className="terminal-reason">{tab.words}</span>}
    {!live && !!tab.retry_at && <Countdown at={tab.retry_at} stop={() => view?.control({ op: 'disconnect' })} />}
    {tab.state === 'connected' && tab.detail?.text && <span className="terminal-detail" title={tab.detail.text}>
      {tab.detail.text.split(' · ').slice(0, 2).join(' · ')}</span>}
    {tab.state === 'connected' && tab.detail?.weak && <span className="terminal-flag terminal-weak" title={ASK_COPY.weakHint}>
      <ShieldAlert size={13} aria-hidden /> {ASK_COPY.weak}</span>}
    {tab.view_only && <span className="terminal-flag"><Eye size={13} aria-hidden /> {TERMINAL_COPY.viewOnly}</span>}
    {trouble && <span className="terminal-trouble">⚠ {trouble}
      {link === 'elsewhere' && <button type="button" className="terminal-action" onClick={() => view?.showHere()}>{TERMINAL_COPY.showHere}</button>}
    </span>}
    <span className="terminal-status-gap" />
    {live
      ? <button type="button" className="terminal-action" onClick={() => view?.control({ op: 'disconnect' })}>
        <Unplug size={14} />{waiting ? SERIAL_COPY.stopWaiting : TERMINAL_COPY.disconnect}</button>
      : <button type="button" className="terminal-action wire" disabled={link === 'gone'} onClick={() => view?.control({ op: 'reconnect' })}>
        <RefreshCw size={14} />{TERMINAL_COPY.reconnect}</button>}
    <label className="terminal-check" title={TERMINAL_COPY.viewOnlyHint}>
      <input type="checkbox" checked={tab.view_only} onChange={event => view?.control({ op: 'view_only', on: event.target.checked })} />
      {TERMINAL_COPY.viewOnly}</label>
    {breaks && <button type="button" className="terminal-action wire" disabled={tab.state !== 'connected'} onClick={() => view?.control({ op: 'break' })}>
      <Zap size={14} />{TERMINAL_COPY.sendBreak}</button>}
    <button type="button" className="ghost icon" title={`${TERMINAL_COPY.find} (Ctrl+Shift+F)`} aria-label={TERMINAL_COPY.find}
      onClick={() => view?.find()}><Search size={15} /></button>
    <button type="button" className="ghost icon" title={TERMINAL_COPY.copyAll} aria-label={TERMINAL_COPY.copyAll}
      onClick={() => view?.copyAll()}><Copy size={15} /></button>
    <button type="button" className="ghost icon" title={dark ? 'Light terminal' : 'Dark terminal'}
      aria-label={dark ? 'Light terminal' : 'Dark terminal'} onClick={() => setDark(!dark)}>{dark ? <Sun size={15} /> : <Moon size={15} />}</button>
    {!full && <button type="button" className="ghost icon" title="Full view: only the terminal (Exit with the bar's button)"
      aria-label="Full view" onClick={() => setFull(true)}><Maximize2 size={15} /></button>}
  </div>;
}

/** The automatic reconnect counting down (TERM-24), with Stop. */
function Countdown({ at, stop }: { at: number; stop: () => void }) {
  const [now, setNow] = useState(Date.now());
  useEffect(() => {
    const timer = window.setInterval(() => setNow(Date.now()), 500);
    return () => window.clearInterval(timer);
  }, []);
  return <span className="terminal-trouble" role="timer">
    <RefreshCw size={13} aria-hidden /> {TERMINAL_COPY.retrying(Math.max(0, Math.ceil((at - now) / 1000)))}
    <button type="button" className="terminal-action" onClick={stop}>{TERMINAL_COPY.stopRetry}</button>
  </span>;
}
