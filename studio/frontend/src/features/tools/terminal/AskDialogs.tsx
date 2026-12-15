import { useState } from 'react';
import { PopupDialog } from '../../../ui/PopupDialog';

/** A one-field name box (new folder, rename folder); the engine checks the name. */
export function NameDialog({ title, label, initial, save, close }: {
  title: string; label: string; initial: string; save: (name: string) => Promise<unknown>; close: () => void;
}) {
  const [name, setName] = useState(initial);
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  return <PopupDialog title={title} label={title} busy={busy} close={close}>
    <form className="terminal-dialog" onSubmit={event => {
      event.preventDefault();
      setBusy(true);
      save(name).then(close, (reason: Error) => { setError(reason.message); setBusy(false); });
    }}>
      <label className="terminal-field wide"><span>{label}</span>
        <input autoFocus data-autofocus value={name} onChange={event => { setName(event.target.value); setError(''); }} /></label>
      {error && <p className="side-error" role="alert">{error}</p>}
      <div className="popup-actions">
        <button type="button" className="ghost" disabled={busy} onClick={close}>Cancel</button>
        <button type="submit" className="primary" disabled={busy}>Save</button>
      </div>
    </form>
  </PopupDialog>;
}

/** A yes/no question before a delete. */
export function ConfirmDialog({ question, yes, run, close }: {
  question: string; yes: string; run: () => Promise<unknown>; close: () => void;
}) {
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  return <PopupDialog title={question} label={question} busy={busy} close={close}>
    {error && <p className="side-error" role="alert">{error}</p>}
    <div className="popup-actions">
      <button type="button" className="ghost" disabled={busy} onClick={close}>Cancel</button>
      <button type="button" className="danger" disabled={busy} autoFocus data-autofocus onClick={() => {
        setBusy(true);
        run().then(close, (reason: Error) => { setError(reason.message); setBusy(false); });
      }}>{yes}</button>
    </div>
  </PopupDialog>;
}
