import { SquareTerminal } from 'lucide-react';
import { useCallback, useEffect, useRef, useState, type ReactNode } from 'react';
import { terminalApi, type Folder, type SavedSession, type SessionFields } from '../../../api/terminal';
import type { TabInfo } from '../../../api/terminalFrames';
import { TERMINAL_COPY } from '../../../copy/terminal';
import { useFullView } from '../../../state/useFullView';
import { FullView } from '../../../ui/FullView';
import { ConfirmDialog, NameDialog } from './AskDialogs';
import { checkPaste, type PasteReport } from './pasteCheck';
import { PastePrompt } from './PastePrompt';
import { SessionDialog } from './SessionDialog';
import { SessionList } from './SessionList';
import { StatusBar } from './StatusBar';
import { TerminalTabs } from './TerminalTabs';
import { TerminalView, type ViewHandle } from './TerminalView';
import { useSavedSessions } from './useSavedSessions';
import { useTerminalLook } from './useTerminalLook';
import { useTerminalTabs } from './useTerminalTabs';
import './terminal.css';

type Dialog =
  | { kind: 'session'; session: SavedSession | null; folder: string }
  | { kind: 'folder'; folder: Folder | null }
  | { kind: 'confirm'; question: string; yes: string; run: () => Promise<unknown> }
  | { kind: 'paste'; report: PasteReport; target: string; send: () => void };

/** Tools › Terminal (ADR-0154): saved sessions on the left, tabs directly on the terminal, a slim
 *  status bar under it, nothing above it. The app sidebar shows icons only while it is open. */
export function TerminalTool({ header, projectId, revision }: {
  header: ReactNode; projectId: string; revision: number;
}) {
  const tabs = useTerminalTabs();
  const saved = useSavedSessions(projectId, revision);
  const { look, dark, setDark, folded, setFolded } = useTerminalLook();
  const [full, setFull] = useFullView('terminal');
  const [dialog, setDialog] = useState<Dialog | null>(null);
  const [problem, setProblem] = useState('');
  const views = useRef<Record<string, ViewHandle>>({});
  const [, setViewCount] = useState(0);

  useEffect(() => {
    const root = document.documentElement;
    root.setAttribute('data-compact-nav', '');
    return () => root.removeAttribute('data-compact-nav');
  }, []);

  const register = useCallback((tab: string, handle: ViewHandle | null) => {
    if (handle) views.current[tab] = handle; else delete views.current[tab];
    setViewCount(count => count + 1);
  }, []);
  const target = useRef('');
  const askPaste = useCallback((text: string, send: () => void) => {
    const report = checkPaste(text);
    if (report.ask || report.control) setDialog({ kind: 'paste', report, target: target.current, send }); else send();
  }, []);
  const connect = useCallback(async (session: SessionFields) => {
    setProblem('');
    await tabs.open(session);
  }, [tabs.open]);
  const openSaved = (session: SavedSession) => { connect(session).catch((reason: Error) => setProblem(reason.message)); };
  const saveSession = async (fields: SessionFields) => {
    const answer = await terminalApi.saveSession(fields);
    await saved.reload();
    return answer.session;
  };
  const closeTab = (tab: TabInfo) => { void tabs.close(tab.id); };

  const activeTab = tabs.tabs.find(tab => tab.id === tabs.active) ?? null;
  target.current = activeTab ? `${activeTab.name} (${activeTab.address})` : '';
  const main = <div className="terminal-main" style={{ background: look.palette.background }}>
    <TerminalTabs tabs={tabs.tabs} active={tabs.active} choose={tabs.setActive} close={closeTab}
      add={() => setDialog({ kind: 'session', session: null, folder: '' })} />
    <div className="terminal-stack" style={{ background: look.palette.background }}>
      {tabs.tabs.map(tab => <TerminalView key={tab.id} tab={tab} active={tab.id === tabs.active} look={look}
        onInfo={tabs.update} onLink={tabs.link} register={register} askPaste={askPaste} />)}
      {tabs.tabs.length === 0 && <div className="terminal-empty">
        <SquareTerminal size={36} aria-hidden /><strong>{TERMINAL_COPY.noTabs}</strong><span>{TERMINAL_COPY.noTabsHint}</span>
        <button type="button" className="primary" onClick={() => setDialog({ kind: 'session', session: null, folder: '' })}>
          {TERMINAL_COPY.newSession}</button>
      </div>}
    </div>
    {(problem || tabs.error) && <p className="side-error terminal-problem" role="alert">{problem || tabs.error}</p>}
    <StatusBar tab={activeTab} link={activeTab ? tabs.links[activeTab.id] : undefined}
      view={activeTab ? views.current[activeTab.id] : undefined} dark={dark} setDark={setDark} full={full} setFull={setFull} />
  </div>;

  return <div className={`terminal-tool${folded ? ' folded' : ''}`}>
    {!full && <SessionList header={header} list={saved.list} error={saved.error} folded={folded} setFolded={setFolded} actions={{
      open: openSaved,
      edit: session => setDialog({ kind: 'session', session, folder: session.folder ?? '' }),
      duplicate: session => setDialog({ kind: 'session', folder: session.folder ?? '',
        session: { ...session, id: '', name: `${session.name} (copy)` } }),
      remove: session => setDialog({ kind: 'confirm', question: TERMINAL_COPY.deleteSession(session.name), yes: TERMINAL_COPY.remove,
        run: () => terminalApi.deleteSession(session.id).then(saved.reload) }),
      create: folder => setDialog({ kind: 'session', session: null, folder }),
      createFolder: () => setDialog({ kind: 'folder', folder: null }),
      renameFolder: folder => setDialog({ kind: 'folder', folder }),
      removeFolder: (folder, count) => setDialog({ kind: 'confirm', question: TERMINAL_COPY.deleteFolder(folder.name, count),
        yes: TERMINAL_COPY.remove, run: () => terminalApi.deleteFolder(folder.id).then(saved.reload) }),
    }} />}
    <FullView full={full} change={setFull} place={TERMINAL_COPY.fullPlace}
      detail={activeTab ? `${activeTab.name} · ${activeTab.address}` : undefined}>{main}</FullView>
    {dialog?.kind === 'session' && <SessionDialog initial={dialog.session} editing={!!dialog.session?.id}
      key={dialog.session?.id ?? 'new'} folders={saved.list?.folders ?? []} folder={dialog.folder} built={tabs.protocols}
      save={saveSession} connect={connect} close={() => setDialog(null)}
      forget={saved.list?.remember ? terminalApi.forgetSecret : undefined} />}
    {dialog?.kind === 'folder' && <NameDialog title={dialog.folder ? TERMINAL_COPY.rename : TERMINAL_COPY.newFolder}
      label={TERMINAL_COPY.folderName} initial={dialog.folder?.name ?? ''} close={() => setDialog(null)}
      save={name => terminalApi.saveFolder(name, dialog.folder?.id).then(saved.reload)} />}
    {dialog?.kind === 'confirm' && <ConfirmDialog question={dialog.question} yes={dialog.yes} run={dialog.run}
      close={() => setDialog(null)} />}
    {dialog?.kind === 'paste' && <PastePrompt report={dialog.report} target={dialog.target} send={dialog.send}
      close={() => setDialog(null)} />}
  </div>;
}
