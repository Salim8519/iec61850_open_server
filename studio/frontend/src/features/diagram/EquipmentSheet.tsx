import { Copy, RotateCw, Share2, Trash2, X } from 'lucide-react';
import type { EquipmentNode, Project } from '../../api/types';
import { kindInfo, setupItems } from '../../equipment/kindInfo';
import { EquipmentSymbol } from '../../equipment/symbols/EquipmentSymbol';
import { StatusPill } from '../../ui/StatusPill';
import { needsStatus, UI_STATUS } from '../../copy/status';
import { SourceEditor } from '../test/SourceEditor';
import { ControlMapping } from './ControlMapping';
import { TwoWayCommands } from './TwoWayCommands';
import { hasButtonCommand } from '../../equipment/twoWay';
import { RelayStatusEditor } from './RelayStatusEditor';
import { MeasurementEditor } from './MeasurementEditor';
import { PointPanelSheet } from './points/PointPanelSheet';
import { TapChangerSheet } from './tap/TapChangerSheet';
import { TapOperate } from './tap/TapOperate';
import { AdvancedSettings, BasicSettings } from './SheetSettings';
import { PushToPanels } from './PushToPanels';
import { StateMappingEditor } from './StateMappingEditor';
import { SwitchHints } from './SwitchHints';
import { SwitchOperate, type Operate } from './SwitchOperate';
import { EquipmentTest, type RunTest } from './EquipmentTest';
import { TEST_COPY } from '../../equipment/testButtons';
import { GooseLinkSection } from './ied/GooseLinkSection';
import { IedSheet } from './ied/IedSheet';
import type { SwitchHints as Hints } from '../../equipment/energization';

type Props = {
  node: EquipmentNode; project: Project; locked: boolean; busy: boolean;
  operation?: string; section?: string; hints?: Hints; update: (data: EquipmentNode['data']) => void; remove: () => void; duplicate: () => void;
  operate: Operate; close: () => void;
  applyColors: (active: string | null, inactive: string | null) => void;
  perform: (task: () => Promise<unknown>) => Promise<void>;
  showFlow?: (iedId: string) => void;
  running: Set<string>; test: RunTest; testMessage?: string;
  /** Push buttons only (change 0180): how many can move into point panels, and the move. */
  pushToPanels?: { count: number; convert: () => void };
};

export function EquipmentSheet({ node, project, locked, busy, operation, section, hints, update, remove, duplicate,
  operate, close, applyColors, perform, showFlow, running, test, testMessage, pushToPanels }: Props) {
  const data = node.data;
  const info = kindInfo(data.kind);
  const switching = ['CB', 'DS', 'ES'].includes(data.kind);
  const twoWay = data.kind === 'DOUBLE_BUTTON';
  const trip = data.kind === 'TRIP_RELAY';
  const push = data.kind === 'PUSH_BUTTON';
  const statusButton = push && data.push_mode !== 'spc_momentary';
  const tapChanger = data.kind === 'TAP_TRANSFORMER';
  const iedComponent = data.kind === 'IED';
  const showState = !['JUNCTION', 'RELAY', 'INFEED', 'MEASUREMENT_LIST', 'POINT_PANEL', 'TAP_TRANSFORMER', 'IED'].includes(data.kind) &&
    (!push || statusButton);
  const showControl = switching || twoWay || trip || (push && !statusButton);
  const canAct = statusButton ? !!data.state_mapping : twoWay ? !!data.state_mapping || hasButtonCommand(data) : !!data.control_binding;
  const missing = setupItems(data).filter(item => !item.done && !item.optional);
  const optional = setupItems(data).filter(item => !item.done && item.optional);
  const linkedIed = (data.control_binding ?? data.off_control ?? data.on_control)?.ied_id ?? (data.state_mapping?.mode === 'contacts_to_dbpos'
    ? data.state_mapping.open.ied_id : data.state_mapping?.source.ied_id);
  const source = data.kind === 'SOURCE' && data.state_mapping?.mode === 'direct' ? data.state_mapping.source : null;
  return <aside className={`sheet cat-${info.category}`} aria-label={`${data.label} properties`}>
    <div className="sheet-head">
      <span className="sheet-head-symbol"><EquipmentSymbol kind={data.kind} size={34} infeed={data.infeed_type} /></span>
      <div className="sheet-title"><h2 title={data.label}>{data.label}</h2><p>{info.name}</p></div>
      <button className="icon ghost" aria-label="Close properties" onClick={close}><X size={18} /></button>
    </div>
    <div className="sheet-body">
      {data.kind !== 'JUNCTION' && <div className="sheet-section" style={{ paddingBottom: 12 }}>
        <StatusPill status={missing.length ? needsStatus(missing.map(item => item.label)) : UI_STATUS.equipment_ready} />
        {optional.length > 0 && <p className="small muted" style={{ margin: '6px 0 0' }}>{TEST_COPY.commandHint}</p>}</div>}
      {locked && section && <section className="sheet-section"><h3>Power</h3>
        <p className="energy-sentence">{section}</p></section>}
      {locked && canAct && <section className="sheet-section"><h3>{TEST_COPY.operateTitle}<span className="sheet-tag"> · {TEST_COPY.operateTag}</span></h3>
        {switching || twoWay ? <SwitchOperate key={node.id} node={node} project={project} busy={busy} operate={operate} />
        : <div className="sheet-actions">{trip ? <>
          <button disabled={busy} onClick={() => operate(node.id, 'reset')}>Reset</button>
          <button className="danger" disabled={busy} onClick={() => operate(node.id, 'operate')}>Operate</button>
        </> : <button className="primary" disabled={busy} onClick={() => operate(node.id, 'press')}>
          {data.push_mode === 'latching_status' ? 'Toggle' : 'Press'}</button>}</div>}
        {switching && <SwitchHints hints={hints} />}
        {operation && <p className="small" role="status" style={{ margin: 0 }}>{operation}</p>}</section>}
      {locked && tapChanger && <TapOperate nodeId={node.id} data={data} message={operation} />}
      {locked && <EquipmentTest node={node} project={project} running={running} busy={busy} test={test} message={testMessage} />}
      {iedComponent ? <IedSheet node={node} project={project} locked={locked} perform={perform} update={update} />
        : <section className="sheet-section"><BasicSettings data={data} locked={locked} update={update} /></section>}
      {showState && <section className="sheet-section"><h3>{info.state} comes from</h3>
        <StateMappingEditor key={`${node.id}:state:${data.push_mode}`} data={data} ieds={project.ieds}
          disabled={locked} update={update} /></section>}
      {showControl && <section className="sheet-section"><h3>Command goes to</h3>
        {twoWay ? <TwoWayCommands key={`${node.id}:control`} data={data} ieds={project.ieds} disabled={locked} update={update} />
          : <ControlMapping key={`${node.id}:control:${data.push_mode}`} data={data} ieds={project.ieds}
            disabled={locked} update={update} />}</section>}
      {data.kind === 'RELAY' && <section className="sheet-section"><h3>Signals on this relay</h3>
        <RelayStatusEditor key={node.id} nodeId={node.id} data={data} project={project} locked={locked}
          update={update} perform={perform} /></section>}
      {data.kind === 'MEASUREMENT_LIST' && <section className="sheet-section"><h3>Measurements in this list</h3>
        <MeasurementEditor key={node.id} nodeId={node.id} data={data} project={project} locked={locked}
          update={update} /></section>}
      {data.kind === 'POINT_PANEL' && <section className="sheet-section"><h3>Points in this panel</h3>
        <PointPanelSheet nodeId={node.id} data={data} project={project} locked={locked} update={update} /></section>}
      {tapChanger && <TapChangerSheet nodeId={node.id} data={data} project={project} locked={locked} update={update} />}
      <GooseLinkSection node={node} project={project} locked={locked} perform={perform} update={update} />
      {push && !locked && pushToPanels && <PushToPanels count={pushToPanels.count} convert={pushToPanels.convert} />}
      {source && <section className="sheet-section"><h3>How the value changes</h3>
        <SourceEditor point={source} project={project} perform={perform} /></section>}
      <section className="sheet-section"><AdvancedSettings data={data} locked={locked} update={update} applyColors={applyColors} />
        {!locked && <div className="row sheet-actions">
          {!['JUNCTION', 'RELAY', 'MEASUREMENT_LIST', 'POINT_PANEL', 'IED', 'DOUBLE_BUTTON'].includes(data.kind) && <button className="ghost" onClick={() =>
            update({ ...data, rotation: (data.rotation + 90) % 360 })}><RotateCw size={16} />Rotate</button>}
          <button className="ghost" onClick={duplicate}><Copy size={16} />Duplicate</button>
          {linkedIed && showFlow && <button className="ghost" onClick={() => showFlow(linkedIed)}>
            <Share2 size={16} />Show signal flow</button>}
          <button className="ghost" style={{ color: 'var(--error)' }} onClick={remove}><Trash2 size={16} />Delete</button>
        </div>}</section>
    </div>
  </aside>;
}
