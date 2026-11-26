import { useContext } from 'react';
import { Check } from 'lucide-react';
import type { EquipmentData } from '../api/types';
import { TWO_WAY_COPY } from '../copy/twoWayButton';
import { CanvasLocked } from './pointPanelContext';
import { colorScheme, paintFor } from './stateColors';
import { halfCommand, halfLabel, hasButtonCommand, hasHalfCommands, twoWayState, type TwoWayHalf } from './twoWay';
import './two-way.css';

const HALVES: TwoWayHalf[] = ['off', 'on'];

/** The two halves of a two-way button on the canvas (ADR-0151, ADR-0153). While running each half is a button;
 *  the canvas sends its action (`data-two-way`) on click. The pressed half carries a tick and its
 *  state colour, so the state never relies on colour alone; moving and bad press neither half. */
export function TwoWayButtonBody({ data, value }: { data: EquipmentData; value: unknown }) {
  const running = useContext(CanvasLocked);
  const state = twoWayState(data, value);
  const scheme = colorScheme(data);
  const ready = running && (hasButtonCommand(data) || !!data.state_mapping);
  // With one single command per half (ADR-0153), a half without its command cannot be clicked.
  const sends = (half: TwoWayHalf) => !!halfCommand(data, half);
  return <div className={`two-way${state.fill ? ` two-way-${state.fill}` : ''}`} role="group" aria-label={data.label}>
    {HALVES.map(half => {
      const word = halfLabel(data, half);
      const pressed = state.half === half;
      const paint = pressed && scheme ? paintFor(half === 'on' ? scheme.active : scheme.inactive) : undefined;
      const style = paint ? { background: paint.fill, color: paint.ink, borderColor: paint.outline } : undefined;
      const content = <>{pressed && <Check size={12} strokeWidth={3} aria-hidden="true" />}<span>{word}</span></>;
      const command = sends(half);
      const missing = hasHalfCommands(data) && !command;
      return ready && !missing
        ? <button key={half} type="button" data-two-way={half} aria-pressed={pressed} style={style}
          className={`two-way-half${pressed ? ' pressed' : ''}${command ? ' wire' : ''}`}
          title={command ? TWO_WAY_COPY.halfCommandHint(word) : TWO_WAY_COPY.halfHint(word)}>{content}</button>
        : <span key={half} className={`two-way-half still${pressed ? ' pressed' : ''}`} style={style}
          title={!running ? TWO_WAY_COPY.stoppedHint : missing ? TWO_WAY_COPY.noHalfCommand(word) : TWO_WAY_COPY.noLink}>{content}</span>;
    })}
  </div>;
}
