import { useEffect, useRef } from 'react';
import { TERMINAL_COPY } from '../../../copy/terminal';
import type { Screen } from './terminalScreen';

/** The right-click menu of a terminal. Right-click itself never pastes (unlike PuTTY): Paste is an
 *  item, and it goes through the same paste check as Ctrl+V. */
export function ScreenMenu({ at, screen, close, find, paste }: {
  at: { x: number; y: number }; screen: Screen; close: () => void; find: () => void; paste: (text: string) => void;
}) {
  const box = useRef<HTMLDivElement>(null);
  useEffect(() => {
    box.current?.querySelector('button')?.focus();
    const away = (event: Event) => {
      if (event instanceof KeyboardEvent ? event.key === 'Escape' : !box.current?.contains(event.target as Node)) close();
    };
    window.addEventListener('mousedown', away);
    window.addEventListener('keydown', away);
    window.addEventListener('blur', close);
    return () => {
      window.removeEventListener('mousedown', away);
      window.removeEventListener('keydown', away);
      window.removeEventListener('blur', close);
    };
  }, [close]);
  const item = (label: string, keys: string, run: () => void, disabled = false) =>
    <button type="button" role="menuitem" disabled={disabled} onClick={() => { close(); run(); screen.focus(); }}>
      <span>{label}</span><kbd>{keys}</kbd></button>;
  const zoom = Number(getComputedStyle(document.documentElement).getPropertyValue('--fit')) || 1;
  return <div className="terminal-menu" role="menu" ref={box} style={{ left: at.x / zoom, top: at.y / zoom }}>
    {item(TERMINAL_COPY.copy, 'Ctrl+Shift+C', () => void screen.copySelection(), !screen.term.hasSelection())}
    {item(TERMINAL_COPY.paste, 'Ctrl+Shift+V', () => void navigator.clipboard?.readText().then(paste, () => {}))}
    {item(TERMINAL_COPY.selectAll, '', () => screen.term.selectAll())}
    {item(TERMINAL_COPY.find, 'Ctrl+Shift+F', find)}
    {item(TERMINAL_COPY.copyAll, '', () => void navigator.clipboard?.writeText(screen.allText()).catch(() => {}))}
    {item(TERMINAL_COPY.clear, '', () => screen.clear())}
  </div>;
}
