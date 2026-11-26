import type { ControlBinding, EquipmentData } from '../api/types';
import { TWO_WAY_COPY } from '../copy/twoWayButton.ts';
import { switchPosition } from './position.ts';

/** The two halves of a two-way button (ADR-0151) and the engine action each one sends. */
export type TwoWayHalf = 'off' | 'on';

export const offLabel = (data: EquipmentData) => data.off_label || 'Off';
export const onLabel = (data: EquipmentData) => data.on_label || 'On';
export const halfLabel = (data: EquipmentData, half: TwoWayHalf) => half === 'off' ? offLabel(data) : onLabel(data);

/** Whether the button sends two single commands, one per half (ADR-0153). */
export const hasHalfCommands = (data: EquipmentData) => !!(data.off_control || data.on_control);

/** Whether the button sends any command: one double command or a single command on either half. */
export const hasButtonCommand = (data: EquipmentData) => !!data.control_binding || hasHalfCommands(data);

/** The command a half sends: its own single command, else the button's double command (or none). */
export function halfCommand(data: EquipmentData, half: TwoWayHalf): ControlBinding | null {
  if (hasHalfCommands(data)) return (half === 'off' ? data.off_control : data.on_control) ?? null;
  return data.control_binding ?? null;
}

/** Display of the reported double point: which half is pressed (none while moving or bad) and the
 *  words under the button. The engine decides the value; this only names it. */
export function twoWayState(data: EquipmentData, value: unknown): { half: TwoWayHalf | null; text: string;
  fill: 'moving' | 'bad' | null } {
  const position = switchPosition(data, value);
  switch (position) {
    case 'Closed': return { half: 'on', text: onLabel(data), fill: null };
    case 'Open': return { half: 'off', text: offLabel(data), fill: null };
    case 'Intermediate': return { half: null, text: TWO_WAY_COPY.moving, fill: 'moving' };
    case 'Invalid': return { half: null, text: TWO_WAY_COPY.bad, fill: 'bad' };
    case 'Awaiting value': return { half: null, text: TWO_WAY_COPY.awaiting, fill: null };
    default: return { half: null, text: TWO_WAY_COPY.notMapped, fill: null };
  }
}
