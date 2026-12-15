import { PASTE_COPY } from '../../../copy/terminal';
import { PopupDialog } from '../../../ui/PopupDialog';
import type { PasteReport } from './pasteCheck';

/** Shown before text with a line break reaches a live device (TERM-34): each line runs as a command. */
export function PastePrompt({ report, target, send, close }: {
  report: PasteReport; target: string; send: () => void; close: () => void;
}) {
  return <PopupDialog title={PASTE_COPY.title} label={PASTE_COPY.title} close={close}>
    <p style={{ margin: 0 }}>{PASTE_COPY.lines(report.lines, target)}</p>
    {report.control && <p className="side-error" style={{ margin: 0 }}>⚠ {PASTE_COPY.control}</p>}
    <pre className="terminal-paste-preview">{report.preview.join('\n')}{report.lines > report.preview.length ? '\n…' : ''}</pre>
    <div className="popup-actions">
      <button type="button" className="ghost" onClick={close}>{PASTE_COPY.cancel}</button>
      <button type="button" className="primary wire" autoFocus data-autofocus onClick={() => { close(); send(); }}>{PASTE_COPY.send}</button>
    </div>
  </PopupDialog>;
}
