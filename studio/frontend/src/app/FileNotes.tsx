import { useSyncExternalStore } from 'react';
import { FolderOpen, Upload } from 'lucide-react';
import { fileWindowOpen, subscribeFileWindow } from '../api/files';
import { FILE_COPY } from '../copy/files';
import './file-notes.css';

/** While the engine's Windows Open or Save window is open (ADR-0156): it belongs to Windows, not
 *  to this page, so the page says where to look. It blocks nothing; a second Open is refused in
 *  words by the engine. */
export function FileWindowNote() {
  const open = useSyncExternalStore(subscribeFileWindow, fileWindowOpen);
  if (!open) return null;
  return <div className="file-window-note" role="status"><FolderOpen size={18} aria-hidden />
    <span><strong>{open === 'save' ? FILE_COPY.saveWaiting : FILE_COPY.openWaiting}</strong> {FILE_COPY.waitingHint}</span></div>;
}

/** Over the window while files are dragged onto it: what a drop does, or why it cannot now. */
export function FileDropNote({ blocked }: { blocked: string | null }) {
  return <div className={`file-drop-note${blocked ? ' blocked' : ''}`} role="status" aria-live="polite">
    <div className="file-drop-card"><Upload size={28} aria-hidden />
      <strong>{blocked ?? FILE_COPY.drop}</strong>{!blocked && <span>{FILE_COPY.dropKinds}</span>}</div></div>;
}
