import { ChevronDown, ChevronRight, FolderPlus, MoreHorizontal, PanelLeftClose, PanelLeftOpen, Plus } from 'lucide-react';
import { useState, type ReactNode } from 'react';
import type { Folder, SavedList, SavedSession } from '../../../api/terminal';
import { protocolBadge, sessionAddress, TERMINAL_COPY } from '../../../copy/terminal';
import { Menu } from '../../../ui/Menu';

export type ListActions = {
  open: (session: SavedSession) => void; edit: (session: SavedSession) => void;
  duplicate: (session: SavedSession) => void; remove: (session: SavedSession) => void;
  create: (folder: string) => void; createFolder: () => void;
  renameFolder: (folder: Folder) => void; removeFolder: (folder: Folder, count: number) => void;
};

/** Sessions sorted by name as people read numbers ("Bay 2" before "Bay 10"). */
export const byName = (a: { name: string }, b: { name: string }) => a.name.localeCompare(b.name, 'en', { numeric: true });

/** A session matches the filter by its name, address or folder name. */
export function matches(session: SavedSession, folderName: string, filter: string) {
  const words = filter.trim().toLowerCase();
  if (!words) return true;
  return [session.name, session.address ?? sessionAddress(session), session.host ?? '', folderName]
    .some(text => text.toLowerCase().includes(words));
}

/** The saved sessions column (TERM-01): the tool header on top, folders with rows that show
 *  the protocol badge and the address in monospace; it folds to a 52 px strip. */
export function SessionList({ header, list, error, folded, setFolded, actions }: {
  header: ReactNode; list: SavedList | null; error: string; folded: boolean; setFolded: (folded: boolean) => void;
  actions: ListActions;
}) {
  const [filter, setFilter] = useState('');
  const [shut, setShut] = useState<Record<string, boolean>>({});
  if (folded) {
    return <aside className="terminal-sessions folded" aria-label={TERMINAL_COPY.sessions}>
      <button type="button" className="ghost icon" title={TERMINAL_COPY.unfold} aria-label={TERMINAL_COPY.unfold}
        onClick={() => setFolded(false)}><PanelLeftOpen size={18} /></button>
      <button type="button" className="ghost icon" title={TERMINAL_COPY.newSession} aria-label={TERMINAL_COPY.newSession}
        onClick={() => actions.create('')}><Plus size={18} /></button>
      <span className="terminal-strip-label">{TERMINAL_COPY.sessions}</span>
    </aside>;
  }
  const sessions = list?.sessions ?? [];
  const folders = [...(list?.folders ?? [])].sort(byName);
  const names = Object.fromEntries(folders.map(folder => [folder.id, folder.name]));
  const shown = sessions.filter(session => matches(session, names[session.folder ?? ''] ?? '', filter)).sort(byName);
  const row = (session: SavedSession) => <div key={session.id} className="terminal-session-row" role="treeitem" tabIndex={0}
    data-problem={session.problem ? 'yes' : undefined} aria-label={`${session.name} ${session.address ?? ''}`}
    title={session.problem ?? `${TERMINAL_COPY.open}: ${session.address ?? sessionAddress(session)}`}
    onDoubleClick={() => { if (!session.problem) actions.open(session); }}
    onKeyDown={event => { if (event.key === 'Enter' && !session.problem) actions.open(session); }}>
    <span className="protocol-badge" data-protocol={session.protocol}>{protocolBadge(session.protocol)}</span>
    <span className="terminal-session-text">
      <span className="terminal-session-name">{session.name}</span>
      <span className="terminal-address">{session.address ?? sessionAddress(session)}</span>
      {session.problem && <span className="terminal-session-problem">⚠ {session.problem}</span>}
    </span>
    <Menu label={`${session.name} actions`} trigger={<MoreHorizontal size={16} />} triggerClass="ghost icon" items={[
      { label: TERMINAL_COPY.open, onSelect: () => actions.open(session), disabled: !!session.problem },
      { label: TERMINAL_COPY.edit, onSelect: () => actions.edit(session), disabled: !!session.problem },
      { label: TERMINAL_COPY.duplicate, onSelect: () => actions.duplicate(session), disabled: !!session.problem },
      { label: TERMINAL_COPY.remove, onSelect: () => actions.remove(session) },
    ]} />
  </div>;
  const loose = shown.filter(session => !session.folder || !names[session.folder]);
  return <aside className="terminal-sessions" aria-label={TERMINAL_COPY.sessions}>
    <div className="terminal-sessions-head">{header}</div>
    <div className="terminal-sessions-bar">
      <button type="button" className="primary" onClick={() => actions.create('')}><Plus size={16} />{TERMINAL_COPY.newSession}</button>
      <button type="button" className="ghost icon" title={TERMINAL_COPY.newFolder} aria-label={TERMINAL_COPY.newFolder}
        onClick={actions.createFolder}><FolderPlus size={17} /></button>
      <button type="button" className="ghost icon" title={TERMINAL_COPY.fold} aria-label={TERMINAL_COPY.fold}
        onClick={() => setFolded(true)}><PanelLeftClose size={17} /></button>
    </div>
    <input type="search" className="terminal-filter" value={filter} placeholder={TERMINAL_COPY.filter} aria-label={TERMINAL_COPY.filter}
      onChange={event => setFilter(event.target.value)} />
    {list && <p className="terminal-saved-in small muted">{TERMINAL_COPY.savedIn(list.project)}</p>}
    {error && <p className="side-error" role="alert">{error}</p>}
    <div className="terminal-session-scroll" role="tree" aria-label={TERMINAL_COPY.sessions}>
      {sessions.length === 0 && <p className="small muted">{TERMINAL_COPY.noSessions}</p>}
      {sessions.length > 0 && shown.length === 0 && <p className="small muted">{TERMINAL_COPY.noMatch}</p>}
      {folders.map(folder => {
        const inside = shown.filter(session => session.folder === folder.id);
        const count = sessions.filter(session => session.folder === folder.id).length;
        if (filter.trim() && inside.length === 0) return null;
        const open = !shut[folder.id] || !!filter.trim();
        return <section key={folder.id} className="terminal-folder" role="group" aria-label={folder.name}>
          <div className="terminal-folder-head">
            <button type="button" className="terminal-folder-toggle" aria-expanded={open}
              onClick={() => setShut(current => ({ ...current, [folder.id]: open }))}>
              {open ? <ChevronDown size={15} /> : <ChevronRight size={15} />}<strong>{folder.name}</strong>
              <span className="small muted">{count}</span></button>
            <Menu label={`${folder.name} actions`} trigger={<MoreHorizontal size={16} />} triggerClass="ghost icon" items={[
              { label: TERMINAL_COPY.newSession, onSelect: () => actions.create(folder.id) },
              { label: TERMINAL_COPY.rename, onSelect: () => actions.renameFolder(folder) },
              { label: TERMINAL_COPY.remove, onSelect: () => actions.removeFolder(folder, count) },
            ]} />
          </div>
          {open && inside.map(row)}
        </section>;
      })}
      {loose.length > 0 && folders.length > 0 && <p className="terminal-loose small muted">{TERMINAL_COPY.unsorted}</p>}
      {loose.map(row)}
    </div>
  </aside>;
}
