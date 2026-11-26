import { useEffect, useState } from 'react';
import type { EquipmentData } from '../../api/types';
import { TWO_WAY_COPY, TWO_WAY_PRESETS } from '../../copy/twoWayButton';
import { offLabel, onLabel, type TwoWayHalf } from '../../equipment/twoWay';
import './relay-signals.css';

const CUSTOM = 'custom';
const LIMIT = 12;

/** Words of a two-way button's halves (ADR-0151): a ready pair or the user's own words. Off/On is
 *  saved as no labels at all; every other pair saves both words. Save always: an empty word is never
 *  sent and leaving it empty brings the saved word back. */
export function TwoWayLabels({ data, locked, update }: {
  data: EquipmentData; locked: boolean; update: (data: EquipmentData) => void;
}) {
  const off = offLabel(data), on = onLabel(data);
  const preset = TWO_WAY_PRESETS.findIndex(pair => pair.off === off && pair.on === on);
  const [custom, setCustom] = useState(preset < 0);
  const save = (nextOff: string, nextOn: string) => {
    const { off_label: _off, on_label: _on, ...rest } = data;
    update(nextOff === 'Off' && nextOn === 'On' ? rest : { ...rest, off_label: nextOff, on_label: nextOn });
  };
  const choose = (value: string) => {
    if (value === CUSTOM) { setCustom(true); return; }
    setCustom(false);
    const pair = TWO_WAY_PRESETS[Number(value)];
    save(pair.off, pair.on);
  };
  return <>
    <label>{TWO_WAY_COPY.labelsTitle}<select disabled={locked} value={custom || preset < 0 ? CUSTOM : String(preset)}
      onChange={event => choose(event.target.value)}>
      {TWO_WAY_PRESETS.map((pair, index) => <option key={pair.off} value={index}>{pair.off} / {pair.on}</option>)}
      <option value={CUSTOM}>{TWO_WAY_COPY.custom}</option></select></label>
    {(custom || preset < 0) && <div className="row" style={{ gap: 8, alignItems: 'flex-start' }}>
      <WordField half="off" value={off} locked={locked} change={word => save(word, on)} />
      <WordField half="on" value={on} locked={locked} change={word => save(off, word)} />
    </div>}
    <p className="small muted" style={{ margin: 0 }}>{TWO_WAY_COPY.labelsHint}</p>
  </>;
}

function WordField({ half, value, locked, change }: {
  half: TwoWayHalf; value: string; locked: boolean; change: (word: string) => void;
}) {
  const [text, setText] = useState(value);
  useEffect(() => setText(value), [value]);
  const empty = !text.trim();
  return <div className="stack" style={{ gap: 4, flex: 1 }}>
    <label>{half === 'off' ? TWO_WAY_COPY.offLabel : TWO_WAY_COPY.onLabel}
      <input value={text} disabled={locked} maxLength={LIMIT} aria-invalid={empty}
        onChange={event => { setText(event.target.value); if (event.target.value.trim()) change(event.target.value.trim()); }}
        onBlur={() => { if (empty) setText(value); }} /></label>
    {empty && <p className="relay-error" role="alert">Type a word: it cannot be empty.</p>}
  </div>;
}
