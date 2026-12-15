import { Plus, X } from 'lucide-react';
import type { TabInfo } from '../../../api/terminalFrames';
import { protocolBadge, STATE_WORDS, TERMINAL_COPY } from '../../../copy/terminal';

/** The open sessions, as tabs directly on the terminal (TERM-02): state symbol, protocol badge,
 *  name and address on every tab; the border style follows the state as well (TERM-06). */
export function TerminalTabs({ tabs, active, choose, close, add }: {
  tabs: TabInfo[]; active: string | null; choose: (tab: string) => void; close: (tab: TabInfo) => void; add: () => void;
}) {
  return <div className="terminal-tabs" role="tablist" aria-label={TERMINAL_COPY.tabsLabel}>
    {tabs.map(tab => {
      const state = STATE_WORDS[tab.state] ?? STATE_WORDS.closed;
      return <div key={tab.id} className={`terminal-tab${tab.id === active ? ' active' : ''}`} data-state={tab.state}>
        <button type="button" role="tab" aria-selected={tab.id === active} className="terminal-tab-pick"
          title={`${tab.name} · ${tab.address} · ${state.words}${tab.words && tab.state !== 'connected' ? `: ${tab.words}` : ''}`}
          onClick={() => choose(tab.id)}
          onAuxClick={event => { if (event.button === 1) { event.preventDefault(); close(tab); } }}>
          <span className="terminal-state-symbol" aria-hidden>{state.symbol}</span>
          <span className="protocol-badge" data-protocol={tab.protocol}>{protocolBadge(tab.protocol)}</span>
          <span className="terminal-tab-name">{tab.name}</span>
          <span className="terminal-address">{tab.address}</span>
          <span className="sr-only">{state.words}</span>
        </button>
        <button type="button" className="ghost icon terminal-tab-close" aria-label={`${TERMINAL_COPY.closeTab}: ${tab.name}`}
          title={TERMINAL_COPY.closeTab} onClick={() => close(tab)}><X size={14} /></button>
      </div>;
    })}
    <button type="button" className="ghost icon terminal-tab-add" title={TERMINAL_COPY.newSession}
      aria-label={TERMINAL_COPY.newSession} onClick={add}><Plus size={16} /></button>
  </div>;
}
