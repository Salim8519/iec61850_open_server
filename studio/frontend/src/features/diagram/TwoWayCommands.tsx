import { useState } from 'react';
import type { ControlBinding, EquipmentData, Ied } from '../../api/types';
import { TWO_WAY_COPY as COPY } from '../../copy/twoWayButton';
import { shortRef } from '../../equipment/relayDisplay';
import { halfLabel, hasHalfCommands, type TwoWayHalf } from '../../equipment/twoWay';
import { ControlMapping } from './ControlMapping';

type CommandType = 'pair' | 'double';
const FIELD: Record<TwoWayHalf, 'off_control' | 'on_control'> = { off: 'off_control', on: 'on_control' };

/** Without the two single commands, so the double command can be saved (the engine refuses both). */
function withoutPair(data: EquipmentData): EquipmentData {
  const { off_control: _off, on_control: _on, ...rest } = data;
  return rest;
}

/** "Command goes to" of a two-way button (ADR-0153): two single commands, one per half (the
 *  default), or one double command. A saved command of the other type stays until a new one is
 *  picked; picking one type clears the other, as the engine accepts only one. */
export function TwoWayCommands({ data, ieds, disabled, update }: {
  data: EquipmentData; ieds: Ied[]; disabled: boolean; update: (data: EquipmentData) => void;
}) {
  const [type, setType] = useState<CommandType>(data.control_binding && !hasHalfCommands(data) ? 'double' : 'pair');
  const saved = data.off_control ?? data.on_control;
  const onlyIed = ieds.length === 1 ? ieds[0].id : '';
  const [iedId, setIed] = useState(saved?.ied_id || data.control_binding?.ied_id || onlyIed);
  const ied = ieds.find(item => item.id === iedId);
  const singles = ied?.controls.filter(control => control.cdc === 'SPC') || [];
  const pick = (half: TwoWayHalf, ref: string) => {
    const control = singles.find(item => item.ref === ref);
    const binding: ControlBinding | null = control ? { ied_id: iedId, ref: control.ref } : null;
    const next = { ...data, control_binding: null, [FIELD[half]]: binding };
    const off = half === 'off' ? control : singles.find(item => item.ref === next.off_control?.ref);
    const on = half === 'on' ? control : singles.find(item => item.ref === next.on_control?.ref);
    // Like a double command fills its status, two single commands fill the two state points.
    const autoState = !data.state_mapping && off && on && next.off_control?.ied_id === iedId && next.on_control?.ied_id === iedId;
    update({ ...next, ...(autoState ? { state_mapping: { mode: 'contacts_to_dbpos' as const,
      open: { ied_id: iedId, ref: off.status, report_ref: null }, closed: { ied_id: iedId, ref: on.status, report_ref: null } } } : {}) });
  };
  const selected = (half: TwoWayHalf) => {
    const binding = data[FIELD[half]];
    return binding?.ied_id === iedId ? binding.ref : '';
  };
  return <div className="stack">
    <label>{COPY.commandType}<select disabled={disabled} value={type} onChange={event => setType(event.target.value as CommandType)}>
      <option value="pair">{COPY.twoCommands}</option>
      <option value="double">{COPY.oneCommand}</option>
    </select></label>
    {type === 'double' && <>
      {hasHalfCommands(data) && <p className="small muted" style={{ margin: 0 }}>{COPY.keepPair}</p>}
      <ControlMapping data={data} ieds={ieds} disabled={disabled}
        update={next => update(next.control_binding ? withoutPair(next) : next)} />
    </>}
    {type === 'pair' && <>
      {data.control_binding && !hasHalfCommands(data) && <p className="small muted" style={{ margin: 0 }}>{COPY.keepDouble}</p>}
      <label>IED<select disabled={disabled} value={iedId} onChange={event => setIed(event.target.value)}>
        <option value="">Choose an IED</option>{ieds.map(item => {
          const count = item.controls.filter(control => control.cdc === 'SPC').length;
          return <option key={item.id} value={item.id} disabled={!count}>
            {item.name} — {count ? `${count} single command${count === 1 ? '' : 's'}` : 'no single commands'}</option>;
        })}</select></label>
      {ied && (['off', 'on'] as TwoWayHalf[]).map(half =>
        <label key={half}>{COPY.halfCommand(halfLabel(data, half))}<select disabled={disabled} value={selected(half)}
          onChange={event => pick(half, event.target.value)}>
          <option value="">{COPY.noCommand}</option>{singles.map(control =>
            <option key={control.ref} value={control.ref}>{shortRef(control.ref, ied.name)}</option>)}</select></label>)}
      {ied && !singles.length && <p role="status" className="small muted">No single commands (SPC) in this IED.</p>}
      {hasHalfCommands(data) && <p className="small muted" style={{ margin: 0 }}>
        {COPY.halfCommandNote(halfLabel(data, 'off'), halfLabel(data, 'on'))}</p>}
    </>}
  </div>;
}
