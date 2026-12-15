import { ChevronDown, ChevronUp, X } from 'lucide-react';
import { useState } from 'react';
import { TERMINAL_COPY } from '../../../copy/terminal';
import type { Screen } from './terminalScreen';

/** Find in the scrollback (Ctrl+Shift+F): Enter finds the next match, Shift+Enter the one before. */
export function FindBar({ screen, close }: { screen: Screen; close: () => void }) {
  const [text, setText] = useState('');
  const [missing, setMissing] = useState(false);
  const go = (back: boolean) => { if (text) setMissing(!screen.find(text, back)); };
  return <div className="terminal-find" role="search">
    <input autoFocus value={text} aria-label={TERMINAL_COPY.find} placeholder={TERMINAL_COPY.find}
      onChange={event => { setText(event.target.value); setMissing(false); }}
      onKeyDown={event => {
        if (event.key === 'Enter') { event.preventDefault(); go(event.shiftKey); }
        if (event.key === 'Escape') { event.preventDefault(); close(); }
      }} />
    {missing && <span className="terminal-find-none">Not found</span>}
    <button className="ghost icon" title="Previous match (Shift+Enter)" aria-label="Previous match" onClick={() => go(true)}>
      <ChevronUp size={15} /></button>
    <button className="ghost icon" title="Next match (Enter)" aria-label="Next match" onClick={() => go(false)}>
      <ChevronDown size={15} /></button>
    <button className="ghost icon" title="Close (Esc)" aria-label="Close find" onClick={close}><X size={15} /></button>
  </div>;
}
