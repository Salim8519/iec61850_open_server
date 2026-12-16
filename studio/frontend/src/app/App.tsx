import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { X } from 'lucide-react';
import { useStudio } from '../state/useStudio';
import { OPEN_FILE_ACCEPT } from '../state/projectFile';
import { ImportSelection } from '../features/ieds/ImportSelection';
import { EventLog } from '../features/event-log/EventLog';
import { RecoveryNotice } from '../components/RecoveryNotice';
import { MigrationNotice } from '../components/MigrationNotice';
import { DiagramPage } from '../features/diagram/DiagramPage';
import { DevicesPage } from '../features/devices/DevicesPage';
import { TestPage } from '../features/test/TestPage';
import { SettingsPage } from '../features/settings/SettingsPage';
import { ToolsPage } from '../features/tools/ToolsPage';
import type { ToolId } from '../copy/tools';
import { Sidebar } from './Sidebar';
import { ConnectionNotice, useConnection } from './EngineStatus';
import { TopBar, type FileActions } from './TopBar';
import { useUndoKeys } from './useUndoKeys';
import { useSaveKey } from './useSaveKey';
import { useWindowTitle } from './useWindowTitle';
import { useAutoSaveSwitch } from '../state/useAutoSaveSwitch';
import { CommandContext } from '../state/runCommand';
import { ProjectFileDialog, type ProjectFileMode } from '../features/project/ProjectFileDialog';
import { WorkPanel } from './WorkPanel';
import { TourOverlay } from '../features/tour/TourOverlay';
import { getPreferences, markTourSeen } from '../api/preferences';
import { place, type PlaceId } from './places';
import { useExitConfirm } from './useExitConfirm';
import { placeActivity, toolActivity } from './running';
import { useActivity } from './useActivity';
import { useUpdateStatus } from '../api/updates';
import { GooseConflicts } from '../features/network/GooseConflicts';
import { LeftoverNotice } from '../features/network/LeftoverNotice';
import { useWhatsNew } from '../features/whats-new/useWhatsNew';
import { WhatsNewDialog } from '../features/whats-new/WhatsNewDialog';
import { chooseFile } from '../ui/chooseFile';
import { FILE_COPY } from '../copy/files';
import { useEngineFiles } from './useEngineFiles';
import { useFileDrop } from './useFileDrop';
import { FileDropNote, FileWindowNote } from './FileNotes';

export function App() {
  const studio = useStudio();
  useExitConfirm();
  const [current, setCurrent] = useState<PlaceId>('devices');
  const [activity, setActivity] = useState(false);
  const [flowIed, setFlowIed] = useState<string | undefined>();
  const [tool, setTool] = useState<ToolId | null>(null);
  const [tour, setTour] = useState<number | null>(null);
  const [tourVersion, setTourVersion] = useState(1);
  useEffect(() => {
    getPreferences().then(prefs => {
      setTourVersion(prefs.tour_version);
      if (prefs.tour_seen_version < prefs.tour_version) setTour(prefs.tour_version);
    })
      .catch(() => {});
  }, []);
  const closeTour = useCallback(() => {
    if (tour !== null) markTourSeen(tour).catch(() => {});
    setTour(null);
  }, [tour]);
  const tourGo = useCallback((next: PlaceId) => { setFlowIed(undefined); setCurrent(next); }, []);
  const fileInput = useRef<HTMLInputElement>(null);
  const project = studio.project;
  const locked = project?.runtime !== 'stopped';
  // Stable callbacks keep the memoised diagram toolbar from being rebuilt on every app render.
  const openFile = useCallback(() => chooseFile(fileInput.current), []);
  useEngineFiles(studio.setError);
  // A file dragged from Explorer opens like File › Open (ADR-0156); never while it could not.
  const dropBlocked = () => !project || studio.busy ? FILE_COPY.dropBusy : locked ? FILE_COPY.dropRunning
    : document.querySelector('dialog[open]') ? FILE_COPY.dropDialog : null;
  const dragging = useFileDrop(file => { void studio.importFile(file); }, dropBlocked, studio.setError);
  const [fileDialog, setFileDialog] = useState<ProjectFileMode | null>(null);
  useUndoKeys(studio.history, studio.busy);
  const autoSave = useAutoSaveSwitch(project, studio.perform);
  useSaveKey(studio.save, studio.busy || !project || locked);
  useWindowTitle(project?.name);
  const file: FileActions = useMemo(() => ({ open: openFile, save: studio.save, saveAs: studio.saveAs,
    newProject: () => setFileDialog('new'), close: () => setFileDialog('close') }), [openFile, studio.save, studio.saveAs]);
  const openDevices = useCallback((iedId?: string) => { setFlowIed(iedId); setCurrent('devices'); }, []);
  const info = place(current);
  const running = useActivity(!!project);
  const connection = useConnection(!!project);  // follows the real polls, not "loaded once" (change 0177)
  const update = useUpdateStatus();
  const whatsNew = useWhatsNew(update.status?.current);
  return <CommandContext.Provider value={studio.command}><div className="app">
    <WorkPanel work={studio.importPreview ? null : studio.work} />
    {studio.importPreview && <ImportSelection preview={studio.importPreview} busy={studio.busy}
      error={studio.error} confirm={studio.confirmImport} cancel={studio.cancelImport} work={studio.work} />}
    <Sidebar current={current} go={next => { setFlowIed(undefined); setCurrent(next); }} connection={connection}
      openActivity={() => setActivity(true)} openTour={() => setTour(tourVersion)} openWhatsNew={whatsNew.open} live={placeActivity(project, running)}
      update={update.status} dismissUpdate={version => { update.change({ dismissed: version }).catch(() => {}); }} />
    <div className="main">
      <TopBar title={info.heading} subtitle={info.subtitle} project={project} busy={studio.busy} working={studio.working}
        saveState={studio.saveState} run={studio.runtime} file={file} history={studio.history}
        openNetwork={() => setCurrent('settings')} autoSave={autoSave} />
      <ConnectionNotice state={connection} />
      <RecoveryNotice recovery={project?.startup_recovery} />
      <MigrationNotice notice={project?.migration_notice} />
      {project && <LeftoverNotice running={!!project.running_ieds?.length} perform={studio.perform} />}
      {studio.error && <div className="error-banner" role="alert"><span>{studio.error}</span>
        <button className="ghost" onClick={() => studio.setError('')} aria-label="Dismiss error"><X size={16} /></button></div>}
      <input ref={fileInput} type="file" accept={OPEN_FILE_ACCEPT} style={{ display: 'none' }}
        aria-label="Open CID, SCD or project file" onChange={event => {
          const file = event.target.files?.[0]; if (file) studio.importFile(file); event.target.value = '';
        }} />
      <main className="page">
        {!project && !studio.error && <div className="empty" role="status">
          Opening your last project… Large stations can take a few seconds.</div>}
        {project && current === 'diagram' && <DiagramPage studio={studio} project={project} locked={locked}
          openDevices={openDevices} openFile={openFile} />}
        {project && current === 'devices' && <DevicesPage project={project} locked={locked}
          perform={studio.perform} prepare={studio.prepare} importFile={openFile} addTemplate={studio.addTemplate}
          flowIed={flowIed} openNetwork={() => setCurrent('settings')} />}
        {project && current === 'test' && <TestPage project={project} locked={locked}
          perform={studio.perform} prepare={studio.prepare} refresh={studio.refresh} />}
        {project && current === 'tools' && <ToolsPage project={project} locked={locked} perform={studio.perform}
          tool={tool} openTool={setTool} running={toolActivity(running)} activity={running} runIeds={() => studio.runtime('start')} />}
        {project && current === 'settings' && <SettingsPage project={project} locked={locked} perform={studio.perform}
          openTraffic={() => { setTool('traffic'); setCurrent('tools'); }} update={update} />}
      </main>
    </div>
    {project && <GooseConflicts project={project} />}
    {whatsNew.shown && tour === null && update.status?.current &&
      <WhatsNewDialog current={update.status.current} close={whatsNew.close} />}
    {project && fileDialog && <ProjectFileDialog mode={fileDialog} project={project} close={() => setFileDialog(null)} prepare={studio.prepare}
      confirm={name => studio.replaceProject(fileDialog, name).then(done => { if (done) setCurrent('devices'); return done; })} />}
    {tour !== null && <TourOverlay go={tourGo} close={closeTour} />}
    <FileWindowNote />
    {dragging && <FileDropNote blocked={dropBlocked()} />}
    {activity && <EventLog close={() => setActivity(false)}
      session={project ? `${project.session_id.slice(0, 8)} · revision ${project.revision}` : undefined} />}
  </div></CommandContext.Provider>;
}
