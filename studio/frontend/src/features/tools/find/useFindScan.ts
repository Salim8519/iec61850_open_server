import { useCallback, useEffect, useRef, useState } from 'react';
import { findApi, type ScanNetworks } from '../../../api/find';
import { liveFeed } from '../../../api/polls';
import { SCAN_STATUS, scanApi, type ScanStatus } from '../../../api/tools';

const NETWORKS = '/tools/scan/networks';

/** Find IEDs state (change 0248): the networks from the Go engine, the chosen one, the port and the
 *  scan. Nothing is scanned until Search; the engine decides the first choice and reads the cards
 *  fresh when Search is pressed. The list's words follow the engine's 10 s card list. */
export function useFindScan() {
  const [plan, setPlan] = useState<ScanNetworks | null>(null);
  const [scan, setScan] = useState<ScanStatus | null>(null);
  const [choice, setChoice] = useState('');
  const [port, setPort] = useState('102');
  const [error, setError] = useState('');
  const scanning = scan?.state === 'scanning';
  const busy = useRef(false);
  const fail = useCallback((reason: Error) => setError(reason.message), []);
  const run = useCallback((task: () => Promise<ScanStatus>) => {
    if (busy.current) return;
    busy.current = true; setError('');
    task().then(setScan).catch(fail).finally(() => { busy.current = false; });
  }, [fail]);
  useEffect(() => {
    Promise.all([findApi.networks(true), scanApi.status()]).then(([networks, status]) => {
      setPlan(networks); setScan(status); setChoice(networks.chosen);
      if (networks.settings.port) setPort(String(networks.settings.port));
    }).catch(fail);
  }, [fail]);
  useEffect(() => {
    if (!scanning) return undefined;
    return liveFeed.subscribe<ScanStatus>(SCAN_STATUS, 300, setScan);
  }, [scanning]);
  useEffect(() => liveFeed.subscribe<ScanNetworks>(NETWORKS, 10000, setPlan), []);
  const choose = (key: string) => { setChoice(key); setError(''); };
  return { plan, scan, choice, choose, port, setPort, error, scanning,
    search: () => run(() => findApi.search(choice, Number(port) || 102)),
    scanRange: (range: string, card: string) => run(() => findApi.range(range, Number(port) || 102, card)),
    stop: () => scanApi.stop().then(setScan).catch(fail) };
}
