import { Radar, RefreshCw, Square } from 'lucide-react';
import { useCallback, useState } from 'react';
import { FIND_MODE_COPY as COPY } from '../../../copy/find';
import { FIND_COPY } from '../../../copy/tools';
import { HelpTip } from '../../../ui/HelpTip';
import { SegmentedControl } from '../../../ui/SegmentedControl';
import { AutoNetworks } from './AutoNetworks';
import { FindResults } from './FindResults';
import { RangeForm } from './RangeForm';
import { useFindScan } from './useFindScan';
import '../explorer/explorer.css';
import './find.css';

/** Find IEDs (ADR-0152): Automatic checks every network of the connected cards by itself; Specific
 *  range checks typed addresses from a chosen card. One toolbar row (the networks open from a button),
 *  a thin progress line, then the results (ADR-0064). */
export function FindTool({ openExplorer, known }: {
  openExplorer: (host: string, port: number, card?: string) => void; known: string[];
}) {
  const find = useFindScan();
  const [ready, setReadyState] = useState<{ range: string; card: string } | null>(null);
  const setReady = useCallback((value: { range: string; card: string } | null) => setReadyState(value), []);
  const { plan, scan, mode, scanning } = find;
  const percent = scan && scan.total ? Math.round((scan.probed / scan.total) * 100) : 0;
  const settings = plan?.settings;
  return <>
    <div className="card find-bar">
      <div className="find-form">
        <SegmentedControl<'auto' | 'range'> label={COPY.modeLabel} value={mode} disabled={scanning}
          onChange={find.setMode} options={[{ value: 'auto', label: COPY.auto, title: COPY.autoHint },
            { value: 'range', label: COPY.range, title: COPY.rangeHint }]} />
        <label className="find-port">{FIND_COPY.port}
          <input value={find.port} onChange={event => find.setPort(event.target.value.replace(/\D/g, ''))}
            disabled={scanning} inputMode="numeric" /></label>
        {mode === 'auto' && plan && <AutoNetworks networks={plan.networks} groups={scan?.mode === 'auto' ? scan.groups ?? [] : []}
          scanning={scanning} include={find.include} />}
        {mode === 'range' && plan && <RangeForm cards={plan.cards} saved={settings?.specific ?? settings?.range ?? ''}
          savedCard={settings?.card ?? ''} port={find.port} scanning={scanning} setReady={setReady} />}
        {scanning
          ? <button className="danger" onClick={find.stop}><Square size={16} />{COPY.stop}</button>
          : mode === 'auto'
            ? <button className="primary" disabled={!plan} title={COPY.scanAgainHint} onClick={find.scanAll}>
              <RefreshCw size={16} />{COPY.scanAgain}</button>
            : <button className="primary" disabled={!ready} onClick={() => ready && find.scanRange(ready.range, ready.card)}>
              <Radar size={16} />{COPY.find}</button>}
        <HelpTip text={mode === 'auto' ? COPY.networksHelp : COPY.rangeHelp} label="How does Find IEDs work?" />
      </div>
      {find.error && <p className="explorer-error find-error" role="alert">{find.error}</p>}
      <div className={`find-progress${scanning ? '' : ' idle'}`} role="progressbar" aria-label="Scan progress"
        aria-valuenow={scanning ? percent : 0} aria-valuemin={0} aria-valuemax={100}>
        <span style={{ width: `${scanning ? percent : 0}%` }} /></div>
    </div>
    <FindResults scan={scan} percent={percent} known={known} openExplorer={openExplorer} />
  </>;
}
