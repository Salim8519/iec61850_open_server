import { useCallback, useEffect, useRef, useState } from 'react';
import { findApi, type FindMode, type ScanNetworks } from '../../../api/find';
import { liveFeed } from '../../../api/polls';
import { SCAN_STATUS, scanApi, type ScanStatus } from '../../../api/tools';

const NETWORKS = '/tools/scan/networks';

/** Find IEDs state (ADR-0152): the automatic plan from the Go engine, the scan, the mode and port.
 *  Automatic starts by itself when the page opens and again, for the new networks only, when the
 *  engine's plan changes (a card was plugged in). The engine decides what is scanned. */
export function useFindScan() {
  const [plan, setPlan] = useState<ScanNetworks | null>(null);
  const [scan, setScan] = useState<ScanStatus | null>(null);
  const [mode, setModeState] = useState<FindMode>('auto');
  const [port, setPort] = useState('102');
  const [error, setError] = useState('');
  const signature = useRef<string | null>(null);
  const scanning = scan?.state === 'scanning';
  const busy = useRef(false);
  const fail = useCallback((reason: Error) => setError(reason.message), []);
  const run = useCallback((task: () => Promise<ScanStatus>) => {
    if (busy.current) return;
    busy.current = true; setError('');
    task().then(setScan).catch(fail).finally(() => { busy.current = false; });
  }, [fail]);
  // Open: read the plan and the last scan; Automatic starts by itself (only the new networks when the
  // last automatic results are still here, so coming back to the page does not scan everything again).
  useEffect(() => {
    Promise.all([findApi.networks(true), scanApi.status()]).then(([networks, status]) => {
      setPlan(networks); setScan(status);
      signature.current = networks.signature;
      const chosen = networks.settings.mode ?? 'auto';
      setModeState(chosen);
      if (networks.settings.port) setPort(String(networks.settings.port));
      if (chosen === 'auto' && status.state !== 'scanning')
        run(() => findApi.auto(networks.settings.port || 102, status.mode === 'auto' && !!status.groups));
    }).catch(fail);
  }, [run, fail]);
  useEffect(() => {
    if (!scanning) return undefined;
    return liveFeed.subscribe<ScanStatus>(SCAN_STATUS, 300, setScan);
  }, [scanning]);
  // Every 5 s the engine's plan; a changed signature in Automatic scans the new networks only.
  useEffect(() => liveFeed.subscribe<ScanNetworks>(NETWORKS, 5000, value => {
    setPlan(value);
    const changed = signature.current !== null && value.signature !== signature.current;
    signature.current = value.signature;
    if (changed && mode === 'auto' && !scanning) run(() => findApi.auto(Number(port) || 102, true));
  }), [mode, port, scanning, run]);
  const setMode = (next: FindMode) => { setModeState(next); findApi.mode(next).catch(fail); };
  const include = (card: string, on: boolean) => findApi.include(card, on).then(value => {
    setPlan(value);
    signature.current = value.signature;
    if (on && mode === 'auto' && !scanning) run(() => findApi.auto(Number(port) || 102, true));
  }).catch(fail);
  return { plan, scan, mode, port, setPort, error, scanning, setMode, include,
    scanAll: () => run(() => findApi.auto(Number(port) || 102)),
    scanRange: (range: string, card: string) => run(() => findApi.range(range, Number(port) || 102, card)),
    stop: () => scanApi.stop().then(setScan).catch(fail) };
}
