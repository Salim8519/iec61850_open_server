import { ArrowLeft, Network, Radar, Radio, Router, SquareTerminal, Telescope } from 'lucide-react';
import { useEffect, useState, type ReactNode } from 'react';
import type { Activity } from '../../api/activity';
import { terminalAvailable } from '../../api/terminal';
import type { Project } from '../../api/types';
import { TOOLS, TOOLS_COPY, toolHelp, type ToolId } from '../../copy/tools';
import { HelpTip } from '../../ui/HelpTip';
import { ExplorerTool } from './explorer/ExplorerTool';
import { FindTool } from './find/FindTool';
import { knownAddresses } from './find/findFilters';
import { ScadaTool } from './gateway/ScadaTool';
import { SnmpTool } from './snmp/SnmpTool';
import { TerminalTool } from './terminal/TerminalTool';
import { TrafficTool } from './TrafficTool';
import './tools.css';

const ICONS: Record<ToolId, typeof Radio> = {
  explorer: Telescope, find: Radar, gateway: Router, snmp: Network, terminal: SquareTerminal, traffic: Radio };

/** The Tools place: a list of tool cards, or the one open tool with a way back. */
export function ToolsPage({ project, locked, perform, tool, openTool, running, activity, runIeds }: {
  project: Project; locked: boolean; perform: (task: () => Promise<unknown>) => Promise<void>;
  tool: ToolId | null; openTool: (tool: ToolId | null) => void; running: Partial<Record<ToolId, string>>;
  activity: Activity | null; runIeds: () => void;
}) {
  const [target, setTarget] = useState<{ host: string; port: number; card?: string } | undefined>();
  // The Terminal is served by the Go engine only; the Python engine answers 404 and the card stays hidden (TERM-63).
  const [terminal, setTerminal] = useState(false);
  useEffect(() => { void terminalAvailable().then(setTerminal); }, []);
  if (tool) {
    const card = TOOLS.find(entry => entry.id === tool)!;
    const Icon = ICONS[tool];
    // One slim header row per tool: the way back, the title with a "?" that says what the tool is, and the
    // tool's own switch ("Act as" of the SCADA and SNMP tools) on the same row (ADR-0064, ADR-0095).
    const header = (extra?: ReactNode) => <div className="row tool-header">
      <button className="ghost" onClick={() => openTool(null)}><ArrowLeft size={16} />{TOOLS_COPY.back}</button>
      <h2><Icon size={20} aria-hidden /> {card.name}</h2>
      <HelpTip text={toolHelp(card)} label={TOOLS_COPY.whatIsThis} />{extra}
    </div>;
    const page = (tool === 'traffic' ? '' : ' fill-page') + (tool === 'terminal' ? ' terminal-page' : '');
    return <div className={`content${page}`}>
      {tool !== 'gateway' && tool !== 'snmp' && tool !== 'terminal' && header()}
      {tool === 'explorer' && <ExplorerTool target={target} />}
      {tool === 'find' && <FindTool openExplorer={(host, port, card) => { setTarget({ host, port, card }); openTool('explorer'); }}
        known={knownAddresses(project)} />}
      {tool === 'gateway' && <ScadaTool header={header} ieds={project.ieds} runState={project.runtime} runIeds={runIeds} activity={activity} />}
      {tool === 'snmp' && <SnmpTool header={header} />}
      {tool === 'terminal' && <TerminalTool header={header()} projectId={project.id} revision={project.revision} />}
      {tool === 'traffic' && <TrafficTool project={project} locked={locked} perform={perform} />}
    </div>;
  }
  return <div className="content">
    <p className="muted" style={{ margin: 0 }}>{TOOLS_COPY.intro}</p>
    <div className="choice-grid tool-grid">{TOOLS.filter(card => card.id !== 'terminal' || terminal).map(card => {
      const Icon = ICONS[card.id];
      return <button key={card.id} type="button" className="choice tool-card" data-tool={card.id}
        onClick={() => { setTarget(undefined); openTool(card.id); }}>
        <span className="row"><span className="guide-empty-icon tool-icon"><Icon size={20} /></span>
          <strong>{card.name}</strong></span>
        {running[card.id] && <span className="tool-live" data-live={card.id}><span className="live-dot" aria-hidden />
          {running[card.id]}</span>}
        <span>{card.line}</span>
        <span className="small muted"><strong className="small">{TOOLS_COPY.whatIsThis}</strong> {card.hint}</span>
      </button>;
    })}</div>
  </div>;
}
