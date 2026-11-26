import { memo, useCallback, useLayoutEffect, useMemo, useRef, useState, useSyncExternalStore, type ReactNode } from 'react';
import { ReactFlow, Background, Controls, BackgroundVariant, ReactFlowProvider,
  useReactFlow, useStore, getViewportForBounds, applyNodeChanges, addEdge, ConnectionMode, SelectionMode,
  type NodeChange, type EdgeChange, type Connection, type NodeTypes } from '@xyflow/react';
import type { Diagram, EquipmentKind, EquipmentNode as NodeType } from '../../api/types';
import { EquipmentNode } from '../../equipment/EquipmentNode';
import { IedNames, LiveValues, ModeBadges, StoppedIeds } from '../../equipment/liveContext';
import { CanvasLocked } from '../../equipment/pointPanelContext';
import { newTapChanger } from '../../equipment/tapChanger';
import { stableFlowNodes, type FlowNodeCache } from '../../equipment/flowNodes';
import { rememberMeasured, type MeasuredStore } from '../../equipment/measured';
import type { EquipmentValueStore } from '../../equipment/liveValues';
import type { KeyedStore } from '../../equipment/keyedStore';
import { energizedEdges, type EdgeCache, type EnergizationStore } from '../../equipment/energization';
import { EnergizationLegend } from './EnergizationLegend';
import { edgeStep, hasRemoval, nodeStep } from './canvasChanges';
import { createRemovalGesture } from './removalGesture';
import { useZoomTier } from './useZoomTier';
import { addBay, BAYS, type BayKind } from '../../equipment/bayTemplates';
import { fitOptionsFor } from '../../equipment/strayNodes';
import { StrayNotice } from './StrayNotice';
import { clearOfToolbar, toolbarSpace } from './fitPadding';
import { ZOOM_FLOOR, zoomFloor } from './zoomFloor';
import { defaultLabel } from '../../equipment/kindInfo';
import './energization.css';

const nodeTypes: NodeTypes = { equipment: EquipmentNode };
const snapGrid: [number, number] = [20, 20];
const defaultEdgeOptions = { type: 'smoothstep', interactionWidth: 24, style: { stroke: '#1f2937', strokeWidth: 2.5 } };
const connectionLineStyle = { stroke: '#2563eb', strokeWidth: 2, strokeDasharray: '6 4' };
const panButtons = [1, 2];
const fitOptions = { maxZoom: 1, padding: 0.3 };
const multiKeys = ['Shift', 'Control', 'Meta'];
const deleteKeys = ['Delete', 'Backspace'];
const noMenu = (event: React.MouseEvent | MouseEvent) => event.preventDefault();
const NONE_STOPPED: ReadonlySet<string> = new Set();
type Props = {
  diagram: Diagram; locked: boolean; valueStore: EquipmentValueStore; iedNames: Record<string, string>;
  energization: EnergizationStore;
  modeBadges: KeyedStore<string>;
  selection: string[]; setSelection: (ids: string[]) => void; operate: (nodeId: string, action: string) => void;
  change: (diagram: Diagram, group?: string) => void; toolbar?: ReactNode;
  /** View-only layers drawn in flow coordinates (spec signal-layers); never part of the diagram. */
  overlay?: ReactNode;
  /** Right-click on an equipment while running opens its test menu (ADR-0067). */
  nodeMenu?: (nodeId: string, x: number, y: number) => void;
  /** While only some IEDs run (change 0106): the lock badge words and the IEDs that are stopped. */
  lockNote?: ReactNode; stoppedIeds?: ReadonlySet<string>;
};

function FlowCanvas({ diagram, locked, valueStore, iedNames, energization, modeBadges, selection, setSelection, operate, change, toolbar, overlay, nodeMenu,
  lockNote, stoppedIeds = NONE_STOPPED }: Props) {
  const flow = useReactFlow<NodeType>();
  const zoomTier = useZoomTier();
  const selectionRef = useRef(selection);
  selectionRef.current = selection;
  // Drag frames move a local draft; the diagram (history, save, inspector) updates once on drop.
  const draftRef = useRef<NodeType[] | null>(null);
  const [draft, setDraft] = useState<NodeType[] | null>(null);
  const nodeCache = useRef<FlowNodeCache>(new Map());
  const measured = useRef<MeasuredStore>(new Map());
  const edgeCache = useRef<EdgeCache>(new Map());
  const energy = useSyncExternalStore(energization.subscribe, energization.get, energization.get);
  // Deleting a wired item reports its wires and then the item in one tick: one gesture, one Undo step.
  const removals = useMemo(() => createRemovalGesture(), []);
  const edges = useMemo(() => {
    const result = energizedEdges(diagram.edges, energy.edges, edgeCache.current);
    edgeCache.current = result.cache;
    return result.edges;
  }, [diagram.edges, energy]);
  const nodesChanged = useCallback((changes: NodeChange<NodeType>[]) => {
    rememberMeasured(measured.current, changes);
    const selects = changes.filter(change => change.type === 'select');
    if (selects.length) {
      let next = selectionRef.current;
      for (const item of selects) next = item.selected ? next.includes(item.id) ? next : [...next, item.id] :
        next.filter(id => id !== item.id);
      if (next !== selectionRef.current) { selectionRef.current = next; setSelection(next); }
    }
    const structural = changes.filter(change => change.type !== 'select');
    if (locked || !structural.length) return;
    const moving = structural.filter(change => change.type !== 'dimensions');
    if (!moving.length) return;
    const base = draftRef.current ?? diagram.nodes;
    if (moving.length && moving.length === structural.length &&
        moving.every(change => change.type === 'position' && change.dragging)) {
      draftRef.current = applyNodeChanges(moving, base); setDraft(draftRef.current); return;
    }
    const draftNodes = draftRef.current;
    if (draftNodes) { draftRef.current = null; setDraft(null); }
    const step = nodeStep(moving, draftNodes);
    if (hasRemoval(moving)) { const removal = removals.apply(diagram, step); change(removal.diagram, removal.group); }
    else change(step(diagram));
  }, [diagram, locked, change, setSelection, removals]);
  const edgesChanged = useCallback((changes: EdgeChange[]) => {
    if (locked) return;
    const step = edgeStep(changes);
    if (hasRemoval(changes)) { const removal = removals.apply(diagram, step); change(removal.diagram, removal.group); }
    else change(step(diagram));
  }, [diagram, locked, change, removals]);
  const connect = useCallback((connection: Connection) => {
    if (!locked) change({ ...diagram, edges: addEdge({ ...connection, type: 'smoothstep' }, diagram.edges) });
  }, [change, diagram, locked]);
  const projection = useMemo(() => {
    const result = stableFlowNodes(draft ?? diagram.nodes, new Set(selection), nodeCache.current, measured.current);
    nodeCache.current = result.cache;
    return result.nodes;
  }, [diagram.nodes, draft, selection]);
  // Far-away strays stay out of Fit view, so the drawing is always what you see first (change 0180).
  // Fit view also keeps the drawing below the floating toolbar (change 0187).
  const canvasRef = useRef<HTMLDivElement>(null);
  const [barSpace, setBarSpace] = useState(0);
  useLayoutEffect(() => {
    const canvas = canvasRef.current, bar = canvas?.querySelector('.canvas-toolbar');
    if (!canvas || !bar) return undefined;
    const measure = () => setBarSpace(toolbarSpace(canvas));
    measure();
    const observer = new ResizeObserver(measure);
    observer.observe(bar);
    return () => observer.disconnect();
  }, []);
  const fit = useMemo(() => fitOptionsFor(diagram.nodes,
    { ...fitOptions, padding: clearOfToolbar(fitOptions.padding, barSpace) }), [diagram.nodes, barSpace]);
  // Fit view may zoom out as far as the whole drawing needs (change 0236), not only to 0.2.
  const width = useStore(state => state.width), height = useStore(state => state.height);
  const floor = useMemo(() => {
    const fitted = ('nodes' in fit ? fit.nodes : diagram.nodes) as readonly { id: string }[];
    if (!width || !height || !fitted.length) return ZOOM_FLOOR;
    const bounds = flow.getNodesBounds(fitted.map(node => node.id));
    return zoomFloor(getViewportForBounds(bounds, width, height, 0, 1, fit.padding).zoom);
  }, [fit, diagram.nodes, width, height, flow]);
  const dragOver = useCallback((event: React.DragEvent) => {
    event.preventDefault(); event.dataTransfer.dropEffect = 'move';
  }, []);
  const drop = useCallback((event: React.DragEvent) => {
    event.preventDefault();
    const kind = event.dataTransfer.getData('application/studio-equipment') as EquipmentKind;
    const bay = event.dataTransfer.getData('application/studio-bay') as BayKind;
    if ((!kind && !bay) || locked) return;
    const position = flow.screenToFlowPosition({ x: event.clientX, y: event.clientY });
    if (bay in BAYS) {
      const result = addBay(diagram, bay, { at: position });
      change(result.diagram); setSelection(result.ids); return;
    }
    const node: NodeType = { id: crypto.randomUUID(), type: 'equipment', position,
      data: { kind, label: defaultLabel(kind, diagram.nodes.filter(n => n.data.kind === kind).length + 1), rotation: 0,
        ...(kind === 'PUSH_BUTTON' ? { push_mode: 'latching_status' as const } : {}),
        ...(kind === 'DOUBLE_BUTTON' ? { initial_position: 'open' as const } : {}),
        ...(kind === 'MEASUREMENT_LIST' ? { measurements: [] } : {}),
        ...(kind === 'POINT_PANEL' ? { ied_id: null, points: [] } : {}),
        ...(kind === 'IED' ? { ied_id: null } : {}),
        ...(kind === 'TAP_TRANSFORMER' ? { tap_changer: newTapChanger() } : {}),
        ...(kind === 'INFEED' ? { infeed_type: 'line' as const, infeed_state: 'live' as const } : {}) } };
    change({ ...diagram, nodes: [...diagram.nodes, node] }); setSelection([node.id]);
  }, [change, diagram, flow, locked, setSelection]);
  const dragStop = useCallback(() => {
    const moved = draftRef.current;
    draftRef.current = null; setDraft(null);
    if (moved && !locked) change({ ...diagram, nodes: moved });
  }, [change, diagram, locked]);
  const nodeClick = useCallback((event: React.MouseEvent, node: NodeType) => {
    if (locked && node.data.kind === 'PUSH_BUTTON') operate(node.id, 'press');
    const half = (event.target as Element).closest?.('[data-two-way]')?.getAttribute('data-two-way');
    if (locked && node.data.kind === 'DOUBLE_BUTTON' && half) operate(node.id, half); // ADR-0151: off or on
  }, [locked, operate]);
  const paneClick = useCallback(() => setSelection([]), [setSelection]);
  const nodeContext = useCallback((event: React.MouseEvent, node: NodeType) => {
    event.preventDefault();
    if (locked && nodeMenu) nodeMenu(node.id, event.clientX, event.clientY);
  }, [locked, nodeMenu]);
  return <LiveValues.Provider value={valueStore}><IedNames.Provider value={iedNames}><ModeBadges.Provider value={modeBadges}>
    <StoppedIeds.Provider value={stoppedIeds}><CanvasLocked.Provider value={locked}>
    <div ref={canvasRef} className={`canvas zoom-${zoomTier}`} onDragOver={dragOver} onDrop={drop}>
      {toolbar}
      {locked && <div className={`canvas-lock${lockNote ? ' partial' : ''}`} role="status">{lockNote ?? 'Running · drawing is locked'}</div>}
      {locked && <EnergizationLegend energy={energy} />}
      <ReactFlow nodes={projection} edges={edges} nodeTypes={nodeTypes}
        onNodesChange={nodesChanged} onEdgesChange={edgesChanged} onConnect={connect}
        onNodeDragStop={dragStop} onSelectionDragStop={dragStop}
        onNodeClick={nodeClick} onPaneClick={paneClick} onPaneContextMenu={noMenu} onNodeContextMenu={nodeContext}
        connectionMode={ConnectionMode.Loose} connectionRadius={36} connectionLineStyle={connectionLineStyle}
        selectionOnDrag panOnDrag={panButtons} selectionMode={SelectionMode.Partial}
        multiSelectionKeyCode={multiKeys} nodeDragThreshold={3}
        nodesDraggable={!locked} nodesConnectable={!locked} deleteKeyCode={locked ? null : deleteKeys}
        snapToGrid snapGrid={snapGrid} minZoom={floor} maxZoom={2} fitView fitViewOptions={fit}
        defaultEdgeOptions={defaultEdgeOptions}>
        <Background variant={BackgroundVariant.Dots} gap={20} size={1.6} color="#b4bcc8" />
        <Controls showInteractive={false} position="bottom-left" fitViewOptions={fit} />
        <StrayNotice diagram={diagram} locked={locked} change={change} />
        {overlay}
      </ReactFlow>
      {!diagram.nodes.length && <div className="canvas-empty"><h2>Start your single-line diagram</h2>
        <p>Press <strong>Add</strong> and pick a circuit breaker. Then connect it to an IED signal on the right.</p></div>}
    </div>
  </CanvasLocked.Provider></StoppedIeds.Provider></ModeBadges.Provider></IedNames.Provider></LiveValues.Provider>;
}

export const Canvas = memo(function Canvas(props: Props) {
  return <ReactFlowProvider><FlowCanvas {...props} /></ReactFlowProvider>;
});
