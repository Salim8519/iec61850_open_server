import { Play, Plug, Square, Unplug } from 'lucide-react';
import { api } from '../../api/client';
import type { Ied, Project } from '../../api/types';
import { RUN_ONE_COPY } from '../../copy/running';

/** Run or connect only this IED (ADR-0067). The top bar Run still starts everything not set to Off.
 * Simulated: its MMS server, reports, polling answers, GOOSE and all its points.
 * Real: a client read (free report blocks, else polling) that sends nothing unless you operate. */
/** Every label the button can show: in the device header the button is as wide as the longest, so
 *  switching Simulate / Monitor real device / Skip never moves Re-import CID and Delete (change 0247). */
const ALL_LABELS = [RUN_ONE_COPY.simulated.start, RUN_ONE_COPY.simulated.stop, RUN_ONE_COPY.real.start, RUN_ONE_COPY.real.stop];

export function RunThisIed({ ied, project, busy, perform, steady = false }: {
  ied: Ied; project: Project; busy: boolean; perform: (task: () => Promise<unknown>) => Promise<void>;
  /** Keep one width for every role and state; Skip keeps the place empty. */
  steady?: boolean;
}) {
  if (ied.role === 'off') return steady ? <span className="run-one-slot" aria-hidden="true">
    <button className="primary" tabIndex={-1} disabled><Play size={16} /><SteadyLabel text="" /></button></span> : null;
  const inRun = (project.running_ieds || []).includes(ied.id);
  const copy = RUN_ONE_COPY[ied.role === 'real' ? 'real' : 'simulated'];
  const Icon = ied.role === 'real' ? (inRun ? Unplug : Plug) : (inRun ? Square : Play);
  return <button className={inRun ? 'danger' : 'primary'} disabled={busy} title={inRun ? copy.stopHint : copy.startHint}
    onClick={() => perform(() => api(`/runtime/ieds/${encodeURIComponent(ied.id)}/${inRun ? 'stop' : 'start'}`, 'POST'))}>
    <Icon size={16} />{steady ? <SteadyLabel text={inRun ? copy.stop : copy.start} /> : inRun ? copy.stop : copy.start}</button>;
}

/** The shown label over the hidden longest ones, in one grid cell: the width never changes. */
function SteadyLabel({ text }: { text: string }) {
  return <span className="steady-label"><span>{text}</span>
    {ALL_LABELS.map(label => <span key={label} aria-hidden="true" className="steady-label-size">{label}</span>)}</span>;
}
