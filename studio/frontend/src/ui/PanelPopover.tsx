import { ChevronDown } from 'lucide-react';
import { useEffect, useLayoutEffect, useRef, useState, type CSSProperties, type ReactNode } from 'react';
import { createPortal } from 'react-dom';
import { closesOnAway } from './menuAway';
import { menuPlace } from './menuPlace';
import { boxIn, viewIn, zoomOf } from './zoomSpace';
import './ui.css';

/** A toolbar button that opens a small panel above the page (placed like Menu, so a narrow panel never
 *  cuts it off). Unlike Menu it holds any content, such as a list with switches, and stays open while
 *  you use it; it closes on Escape, a click outside, a scroll of the page or a resize. */
export function PanelPopover({ trigger, label, disabled, children }: {
  trigger: ReactNode; label: string; disabled?: boolean; children: ReactNode;
}) {
  const [open, setOpen] = useState(false);
  const [place, setPlace] = useState<CSSProperties | null>(null);
  const root = useRef<HTMLButtonElement>(null);
  const panel = useRef<HTMLDivElement>(null);
  useLayoutEffect(() => {
    if (!open || !root.current || !panel.current) return setPlace(null);
    const zoom = zoomOf(panel.current);
    const size = boxIn(panel.current.getBoundingClientRect(), zoom);
    setPlace(menuPlace(boxIn(root.current.getBoundingClientRect(), zoom), { width: size.width, height: size.height },
      viewIn(zoom), 'left', false));
  }, [open]);
  useEffect(() => {
    if (!open) return;
    const inside = (target: EventTarget | null) =>
      root.current?.contains(target as Node) || panel.current?.contains(target as Node);
    const close = (event: MouseEvent | KeyboardEvent) => {
      if (event instanceof KeyboardEvent ? event.key === 'Escape' : !inside(event.target)) setOpen(false);
    };
    const away = (event: Event) => { if (closesOnAway(event.type, event.target, node => !!inside(node))) setOpen(false); };
    window.addEventListener('mousedown', close);
    window.addEventListener('keydown', close);
    window.addEventListener('scroll', away, true);
    window.addEventListener('resize', away);
    return () => {
      window.removeEventListener('mousedown', close);
      window.removeEventListener('keydown', close);
      window.removeEventListener('scroll', away, true);
      window.removeEventListener('resize', away);
    };
  }, [open]);
  return <>
    <button ref={root} type="button" className="panel-pop-button" disabled={disabled} aria-haspopup="dialog"
      aria-expanded={open} onClick={() => setOpen(!open)}>{trigger}<ChevronDown size={15} aria-hidden /></button>
    {open && createPortal(<div ref={panel} className="popover panel-pop" role="dialog" aria-label={label}
      style={place ?? { left: 0, top: 0, visibility: 'hidden' }}>{children}</div>, document.body)}
  </>;
}
