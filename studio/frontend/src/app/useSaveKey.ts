import { useEffect } from 'react';

/** Ctrl+S saves the project (ADR-0139), like File › Save project; it never opens the browser's
 *  own "save page" box. Inside a dialog it does nothing; inside a terminal Ctrl+S belongs to the
 *  device (XOFF), as in every terminal (TERM-33). */
export function useSaveKey(save: () => void, blocked: boolean) {
  useEffect(() => {
    const keyboard = (event: KeyboardEvent) => {
      if (!(event.ctrlKey || event.metaKey) || event.altKey || event.shiftKey || event.key.toLowerCase() !== 's') return;
      if ((event.target as Element | null)?.closest?.('.xterm')) return;
      event.preventDefault();
      if (!blocked && !document.querySelector('dialog[open]')) save();
    };
    window.addEventListener('keydown', keyboard);
    return () => window.removeEventListener('keydown', keyboard);
  }, [save, blocked]);
}
