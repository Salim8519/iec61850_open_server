import { useCallback, useEffect, useState } from 'react';
import { terminalApi, type SessionFields } from '../../../api/terminal';
import type { TabInfo } from '../../../api/terminalFrames';
import type { LinkStatus } from '../../../api/terminalSocket';
import { offerToken } from './TerminalView';

/** The open tabs. They live in the engine, so a page reload lists them again and reattaches. */
export function useTerminalTabs() {
  const [tabs, setTabs] = useState<TabInfo[]>([]);
  const [protocols, setProtocols] = useState<string[]>([]);
  const [active, setActive] = useState<string | null>(null);
  const [links, setLinks] = useState<Record<string, LinkStatus>>({});
  const [error, setError] = useState('');

  useEffect(() => {
    let alive = true;
    terminalApi.tabs().then(answer => {
      if (!alive) return;
      setTabs(answer.tabs);
      setProtocols(answer.protocols ?? []);
      setActive(current => current ?? answer.tabs[0]?.id ?? null);
    }, (reason: Error) => { if (alive) setError(reason.message); });
    return () => { alive = false; };
  }, []);

  const open = useCallback(async (session: SessionFields) => {
    const opened = await terminalApi.open(session);
    offerToken(opened.tab.id, opened.token);
    setTabs(current => [...current, opened.tab]);
    setActive(opened.tab.id);
  }, []);

  const close = useCallback(async (tab: string) => {
    await terminalApi.close(tab).catch(() => {});  // already gone in the engine: just drop it here
    setTabs(current => {
      const index = current.findIndex(item => item.id === tab);
      const rest = current.filter(item => item.id !== tab);
      setActive(now => now !== tab ? now : rest[Math.min(index, rest.length - 1)]?.id ?? null);
      return rest;
    });
  }, []);

  const update = useCallback((info: TabInfo) =>
    setTabs(current => current.map(item => item.id === info.id ? info : item)), []);
  const link = useCallback((tab: string, status: LinkStatus) =>
    setLinks(current => current[tab] === status ? current : { ...current, [tab]: status }), []);

  return { tabs, protocols, active, setActive, links, error, open, close, update, link };
}
