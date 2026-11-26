import { Radar, Square } from 'lucide-react';
import { useCallback, useState } from 'react';
import { TYPED_ADDRESSES } from '../../../api/find';
import { FIND_MODE_COPY as COPY } from '../../../copy/find';
import { FIND_COPY } from '../../../copy/tools';
import { HelpTip } from '../../../ui/HelpTip';
import { FindResults } from './FindResults';
import { RangeForm } from './RangeForm';
import { useFindScan } from './useFindScan';
import '../explorer/explorer.css';
import './find.css';

/** Find IEDs (change 0248): choose a network card, press Search. Every network of every card is in
 *  the list, then "Type addresses…". Nothing is scanned until Search. One toolbar row, a thin
 *  progress line, then the results (ADR-0064). */
export function FindTool({ openExplorer, known }: {
  openExplorer: (host: string, port: number, card?: string) => void; known: string[];
}) {
  const find = useFindScan();
  const [ready, setReadyState] = useState<{ range: string; card: string } | null>(null);
  const setReady = useCallback((value: { range: string; card: string } | null) => setReadyState(value), []);
  const { plan, scan, scanning, choice } = find;
  const typed = choice === TYPED_ADDRESSES;
  const percent = scan && scan.total ? Math.round((scan.probed / scan.total) * 100) : 0;
  const settings = plan?.settings;
  return <>
    <div className="card find-bar">
      <div className="find-form">
        <label className="find-network">{COPY.networkLabel}
          <select value={choice} disabled={scanning || !plan} onChange={event => find.choose(event.target.value)}>
            {plan?.networks.map(network => <option key={network.key} value={network.key}>
              {COPY.networkOption(network)}</option>)}
            <option value={TYPED_ADDRESSES}>{COPY.typeAddresses}</option>
          </select></label>
        <label className="find-port">{FIND_COPY.port}
          <input value={find.port} onChange={event => find.setPort(event.target.value.replace(/\D/g, ''))}
            disabled={scanning} inputMode="numeric" /></label>
        {typed && plan && <RangeForm cards={plan.cards} saved={settings?.specific ?? settings?.range ?? ''}
          savedCard={settings?.card ?? ''} port={find.port} scanning={scanning} setReady={setReady} />}
        {scanning
          ? <button className="danger" onClick={find.stop}><Square size={16} />{COPY.stop}</button>
          : <button className="primary" disabled={!plan || !choice || (typed && !ready)}
            onClick={() => typed ? ready && find.scanRange(ready.range, ready.card) : find.search()}>
            <Radar size={16} />{COPY.search}</button>}
        <HelpTip text={typed ? COPY.rangeHelp : COPY.searchHelp} label="How does Find IEDs work?" />
      </div>
      {find.error && <p className="explorer-error find-error" role="alert">{find.error}</p>}
      <div className={`find-progress${scanning ? '' : ' idle'}`} role="progressbar" aria-label="Scan progress"
        aria-valuenow={scanning ? percent : 0} aria-valuemin={0} aria-valuemax={100}>
        <span style={{ width: `${scanning ? percent : 0}%` }} /></div>
    </div>
    <FindResults scan={scan} percent={percent} known={known} openExplorer={openExplorer} />
  </>;
}
