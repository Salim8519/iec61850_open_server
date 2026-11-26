import { useState } from 'react';
import { Timer } from 'lucide-react';
import { api } from '../../api/client';
import type { CommandOptions, EquipmentNode, Project } from '../../api/types';
import { commandBody, optionsToSend, startOptions } from '../../equipment/commandOptions';
import { isSbo } from '../../equipment/selectOperate';
import { SBO_COPY } from '../../copy/selectOperate';
import { CommandOptionsPanel } from './CommandOptionsPanel';
import { SboCountdown } from './sbo/SboCountdown';
import { useSelectOperate } from './sbo/useSelectOperate';
import { useSboSteps } from './sbo/useSboSteps';
import { halfCommand, halfLabel, hasButtonCommand, hasHalfCommands } from '../../equipment/twoWay';
import { TWO_WAY_COPY } from '../../copy/twoWayButton';

export type Operate = (nodeId: string, action: string, options?: CommandOptions) => Promise<void> | void;
type Action = 'open' | 'close' | 'off' | 'on';

/** Options changed in this tab but not sent yet, per node, so closing the sheet keeps them. */
const shown = new Map<string, CommandOptions>();
const route = (nodeId: string, step: string) => `/equipment/${encodeURIComponent(nodeId)}/${step}`;
const SWITCH_WORDS: Record<Action, string> = { open: 'Open', close: 'Close', off: 'Off', on: 'On' };

/** Open and Close of a breaker, disconnector or earth switch (ADR-0108), or Off and On of a two-way
 *  button in its own words (ADR-0151). A direct control sends at once, exactly as before. An SBO control does too by default (the engine selects and operates in
 *  one request, change 0173); with "step by step" on it selects first and shows the countdown with
 *  Operate and Cancel. The Go engine holds the selection; options are sent only once used. */
export function SwitchOperate({ node, project, busy, operate }: {
  node: EquipmentNode; project: Project; busy: boolean; operate: Operate;
}) {
  const button = node.data.kind === 'DOUBLE_BUTTON';
  const binding = button ? hasButtonCommand(node.data) : !!node.data.control_binding;
  const [first, second]: [Action, Action] = button ? ['off', 'on'] : ['open', 'close'];
  const words = (action: Action) => button && (action === 'off' || action === 'on') ? halfLabel(node.data, action) : SWITCH_WORDS[action];
  // A two-way button may send one single command per half (ADR-0153): each half has its own control.
  const commandOf = (action: Action) => button && (action === 'off' || action === 'on')
    ? halfCommand(node.data, action) : node.data.control_binding;
  const controlOf = (action: Action) => { const bound = commandOf(action);
    return project.ieds.find(ied => ied.id === bound?.ied_id)?.controls.find(item => item.ref === bound?.ref); };
  const sbo = isSbo(controlOf(first)?.model) || isSbo(controlOf(second)?.model);
  const missing = (action: Action) => button && hasHalfCommands(node.data) && !commandOf(action);
  const steps = useSboSteps() && sbo;
  const [options, setOptions] = useState(() => shown.get(node.id) ?? startOptions(node.data.command_options));
  const change = (next: CommandOptions) => { shown.set(node.id, next); setOptions(next); };
  const send = optionsToSend(node.data.command_options, options);
  const flow = useSelectOperate<Action>({
    select: action => api<{ expires_ms: number }>(route(node.id, 'select'), 'POST', commandBody(action, send)),
    operate: async action => { await operate(node.id, action, send); },
    cancel: () => api(route(node.id, 'cancel'), 'POST', {}),
  });
  const held = flow.state.phase !== 'idle';
  const press = (action: Action) => { if (steps) void flow.select(action); else void operate(node.id, action, send); };
  const hint = !binding ? TWO_WAY_COPY.latchHint : !sbo ? SBO_COPY.directHint : steps ? SBO_COPY.sboHint : SBO_COPY.sboOneClick;
  return <>
    <div className="sheet-actions">
      {([first, second] as Action[]).map(action => <button key={action}
        className={[action === second ? 'primary' : '', commandOf(action) ? 'wire' : ''].filter(Boolean).join(' ') || undefined}
        disabled={busy || held || missing(action)} onClick={() => press(action)}
        title={missing(action) ? TWO_WAY_COPY.noHalfCommand(words(action)) : hint}>{words(action)}</button>)}
    </div>
    {binding && sbo && <p className="small muted sbo-model"><Timer size={13} aria-hidden="true" />{hint}</p>}
    <SboCountdown flow={flow} what={words} />
    {binding && <CommandOptionsPanel options={options} change={change} disabled={held} />}
  </>;
}
