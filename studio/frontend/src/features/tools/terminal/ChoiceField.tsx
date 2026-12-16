import { useId, useState } from 'react';
import { DIALOG_COPY } from '../../../copy/terminal';

const CUSTOM = '__custom';

/** A field of known values with Custom… for any other: the list opens on the value in use; a
 *  value not in the list (a saved one, or none yet) or Custom… shows a box to type it. */
export function ChoiceField({ label, value, choices, set, placeholder, numeric, title }: {
  label: string; value: string; choices: [string, string][]; set: (value: string) => void;
  placeholder?: string; numeric?: boolean; title?: string;
}) {
  const id = useId();
  const known = choices.some(([choice]) => choice === value);
  const [picked, setPicked] = useState(false); // Custom… chosen by hand: the box stays while typing
  const [text, setText] = useState(value);
  const custom = picked || !known;
  const type = (typed: string) => { setPicked(true); setText(typed); set(typed); };
  return <div className="terminal-field" title={title}>
    <label htmlFor={id}>{label}</label>
    <select id={id} value={custom ? CUSTOM : value} onChange={event => {
      const chosen = event.target.value;
      if (chosen === CUSTOM) { setPicked(true); setText(value); return; }
      setPicked(false);
      set(chosen);
    }}>
      {choices.map(([choice, words]) => <option key={choice} value={choice}>{words}</option>)}
      <option value={CUSTOM}>{DIALOG_COPY.custom}</option>
    </select>
    {custom && <input className="mono" aria-label={`${label}, ${DIALOG_COPY.custom}`} value={picked ? text : value}
      placeholder={placeholder} inputMode={numeric ? 'numeric' : undefined} spellCheck={false} autoComplete="off"
      onChange={event => type(event.target.value)} />}
  </div>;
}
