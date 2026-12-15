import { RefreshCw } from 'lucide-react';
import { useEffect, useId, useState } from 'react';
import { terminalApi, type SerialPortInfo, type SessionFields } from '../../../api/terminal';
import { SERIAL_COPY } from '../../../copy/terminal';

type Choice = 'data_bits' | 'parity' | 'stop_bits' | 'flow' | 'dtr' | 'rts';

/** A serial session's port and line (TERM-44): the port from this PC's list, with the adapter's
 *  USB name and serial number kept so the same adapter is found again (TERM-25), or typed. */
export function SerialFields({ draft, set }: { draft: SessionFields; set: (changes: Partial<SessionFields>) => void }) {
  const [ports, setPorts] = useState<SerialPortInfo[] | null>(null);
  const [problem, setProblem] = useState('');
  const portId = useId();
  const listId = useId();
  const bauds = useId();
  const load = () => {
    terminalApi.ports().then(answer => { setPorts(answer.ports); setProblem(answer.problem ?? ''); },
      (reason: Error) => setProblem(reason.message));
  };
  useEffect(load, []);
  const name = draft.serial_port ?? '';
  const chosen = ports?.find(port => port.name.toLowerCase() === name.trim().toLowerCase());
  const pick = (value: string) => {
    const port = ports?.find(item => item.name.toLowerCase() === value.trim().toLowerCase());
    set({ serial_port: value, usb_serial: port?.serial_number || undefined });
  };
  const hint = problem || (ports && !ports.length ? SERIAL_COPY.noPorts
    : chosen ? SERIAL_COPY.adapter(chosen.product || chosen.name, chosen.serial_number)
      : name.trim() && ports ? SERIAL_COPY.typed : '');
  const select = (label: string, key: Choice, choices: [string, string][]) =>
    <label className="terminal-field"><span>{label}</span>
      <select value={String(draft[key] ?? choices[0][0])}
        onChange={event => set({ [key]: key === 'data_bits' ? Number(event.target.value) : event.target.value })}>
        {choices.map(([value, words]) => <option key={value} value={value}>{words}</option>)}</select></label>;
  return <>
    <div className="terminal-field wide">
      <label htmlFor={portId}>{SERIAL_COPY.port}</label>
      <span className="terminal-port-pick">
        <input id={portId} autoFocus data-autofocus className="mono" list={listId} value={name} placeholder="COM3"
          spellCheck={false} autoComplete="off" onChange={event => pick(event.target.value)} />
        <button type="button" className="ghost icon" title={SERIAL_COPY.refresh} aria-label={SERIAL_COPY.refresh}
          onClick={load}><RefreshCw size={15} /></button>
      </span>
      <datalist id={listId}>{ports?.map(port =>
        <option key={port.name} value={port.name}>{port.product || (port.usb ? 'USB serial' : 'Serial port')}</option>)}</datalist>
      {hint && <span className="small muted">{hint}</span>}
    </div>
    <label className="terminal-field"><span>{SERIAL_COPY.baud}</span>
      <input className="mono" type="number" min={50} max={4000000} list={bauds} value={draft.baud ?? 9600}
        onChange={event => set({ baud: Math.trunc(Number(event.target.value)) || undefined })} />
      <datalist id={bauds}>{SERIAL_COPY.bauds.map(rate => <option key={rate} value={rate} />)}</datalist></label>
    {select(SERIAL_COPY.dataBits, 'data_bits', SERIAL_COPY.dataBitsChoices)}
    {select(SERIAL_COPY.parity, 'parity', SERIAL_COPY.parityChoices)}
    {select(SERIAL_COPY.stopBits, 'stop_bits', SERIAL_COPY.stopBitsChoices)}
    {select(SERIAL_COPY.flow, 'flow', SERIAL_COPY.flowChoices)}
    {select(SERIAL_COPY.dtr, 'dtr', SERIAL_COPY.levelChoices)}
    {select(SERIAL_COPY.rts, 'rts', SERIAL_COPY.levelChoices)}
  </>;
}
