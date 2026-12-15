import { useCallback, useEffect, useMemo, useState } from 'react';
import { getPreferences, saveListFilter } from '../../../api/preferences';
import { forcedPalette, THEMES } from './terminalTheme';

// Display choices of the Terminal (theme, folded list), remembered by the engine like list
// filters, so they survive a restart and a changed port. Display only: nothing else depends on them.
const STORE = 'terminal';
type Stored = { light?: boolean; folded?: boolean };

const forced = () => typeof matchMedia === 'function' && matchMedia('(forced-colors: active)').matches;

export function useTerminalLook() {
  const [stored, setStored] = useState<Stored>({});
  useEffect(() => {
    let alive = true;
    getPreferences().then(prefs => { if (alive) setStored({ ...(prefs.list_filters?.[STORE] ?? {}) } as Stored); }, () => {});
    return () => { alive = false; };
  }, []);
  const change = useCallback((changes: Stored) => setStored(current => {
    const next = { ...current, ...changes };
    saveListFilter(STORE, next as Record<string, boolean>).catch(() => {});
    return next;
  }), []);
  const fit = Number(getComputedStyle(document.documentElement).getPropertyValue('--fit')) || 1;
  const look = useMemo(() => {
    const base = THEMES[stored.light ? 'light' : 'dark'];
    return { palette: forced() ? forcedPalette(base, '#000000', '#FFFFFF') : base, fontSize: Math.round(14 * fit) };
  }, [stored.light, fit]);
  return {
    look, dark: !stored.light, setDark: (dark: boolean) => change({ light: !dark }),
    folded: !!stored.folded, setFolded: (folded: boolean) => change({ folded }),
  };
}
