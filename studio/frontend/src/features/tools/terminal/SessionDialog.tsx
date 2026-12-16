import { useState } from 'react';
import type { Folder, Protocol, SavedSession, SessionFields } from '../../../api/terminal';
import { DIALOG_COPY, portChoices, PROTOCOLS, sessionAddress } from '../../../copy/terminal';
import { Disclosure } from '../../../ui/Disclosure';
import { PopupDialog } from '../../../ui/PopupDialog';
import { ChoiceField } from './ChoiceField';
import { SerialFields } from './SerialFields';
import { useCards } from './useCards';

type Draft = SessionFields & { portText: string };

const SERIAL_KEYS = ['serial_port', 'usb_serial', 'baud', 'data_bits', 'parity', 'stop_bits', 'flow', 'dtr', 'rts'];
const NETWORK_KEYS = ['host', 'port', 'user', 'card'];

const draftOf = (session: SessionFields | null, folder: string): Draft => ({
  protocol: 'ssh', folder, ...session, portText: session?.port ? String(session.port) : '',
});

/** The fields to send: the port as a number (empty lets the engine use the usual one). */
export function fieldsOf(draft: Draft): SessionFields {
  const { portText, ...rest } = draft;
  const fields: SessionFields = { ...rest };
  delete fields.address;
  delete fields.problem;
  const port = portText.trim();
  if (port === '') delete fields.port; else fields.port = /^\d+$/.test(port) ? Number(port) : port as unknown as number;
  if (!fields.folder) delete fields.folder;
  if (!fields.id) delete fields.id;
  for (const key of fields.protocol === 'serial' ? NETWORK_KEYS : SERIAL_KEYS) delete fields[key]; // the other kind's fields
  return fields;
}

/** New or edit session: protocol tiles, the address, then the rarely needed terminal settings. */
export function SessionDialog({ initial, editing, folders, folder, built, save, connect, forget, close }: {
  initial: SessionFields | null; editing: boolean; folders: Folder[]; folder: string; built: string[];
  save: (fields: SessionFields) => Promise<SavedSession>; connect: (fields: SessionFields) => Promise<void>;
  forget?: (id: string) => Promise<unknown>; close: () => void;
}) {
  const [draft, setDraft] = useState<Draft>(() => draftOf(initial, folder));
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [note, setNote] = useState('');
  const ssh = draft.protocol === 'ssh';
  const telnet = draft.protocol === 'telnet';
  const serial = draft.protocol === 'serial';
  const set = (changes: Partial<Draft>) => { setDraft(current => ({ ...current, ...changes })); setError(''); };
  const protocol = PROTOCOLS.find(item => item.id === draft.protocol)!;
  const ready = built.includes(draft.protocol);
  const cards = useCards(!serial);
  const usualPort = protocol.port ? String(protocol.port) : '';
  const address = draft.host?.trim() ? sessionAddress({ ...draft, port: Number(draft.portText) || undefined }) : '';
  const run = (task: () => Promise<unknown>) => {
    setBusy(true);
    task().then(close, (reason: Error) => { setError(reason.message); setBusy(false); });
  };
  const fields = () => fieldsOf(draft);
  const select = (label: string, key: 'enter' | 'backspace' | 'echo' | 'encoding' | 'telnet_mode', choices: [string, string][]) =>
    <label className="terminal-field"><span>{label}</span>
      <select value={(draft[key] as string | undefined) ?? choices[0][0]} onChange={event => set({ [key]: event.target.value })}>
        {choices.map(([value, words]) => <option key={value} value={value}>{words}</option>)}</select></label>;
  return <PopupDialog title={editing ? DIALOG_COPY.editTitle : DIALOG_COPY.newTitle} label={DIALOG_COPY.newTitle} busy={busy}
    close={close} wide>
    <form className="terminal-dialog" onSubmit={event => {
      event.preventDefault();
      if (ready) run(async () => { await connect(fields()); });
    }}>
      <fieldset className="terminal-protocols"><legend>{DIALOG_COPY.protocol}</legend>
        {PROTOCOLS.map(item => <label key={item.id} className={`terminal-protocol${draft.protocol === item.id ? ' chosen' : ''}`}>
          <input type="radio" name="protocol" value={item.id} checked={draft.protocol === item.id}
            onChange={() => set({ protocol: item.id as Protocol })} />
          <span className="protocol-badge" data-protocol={item.id}>{item.badge}</span>
          <strong>{item.name}</strong><span className="small muted">{item.line}</span>
          {!built.includes(item.id) && <span className="small muted">{DIALOG_COPY.notBuilt(item.name)}</span>}
        </label>)}
      </fieldset>
      <div className="terminal-fields">
        {serial ? <SerialFields key="serial" draft={draft} set={set} /> : <>
          <label className="terminal-field wide"><span>{DIALOG_COPY.host}</span>
            <input autoFocus data-autofocus className="mono" value={draft.host ?? ''} placeholder={DIALOG_COPY.hostHint}
              onChange={event => set({ host: event.target.value })} spellCheck={false} /></label>
          <ChoiceField key={draft.protocol} label={DIALOG_COPY.port} value={draft.portText || usualPort} numeric
            choices={portChoices(draft.protocol)} placeholder={usualPort || DIALOG_COPY.port}
            set={port => set({ portText: port.trim() === usualPort ? '' : port.trim() })} /></>}
        {ssh && <label className="terminal-field"><span>{DIALOG_COPY.user}</span>
          <input className="mono" value={draft.user ?? ''} autoComplete="off" spellCheck={false}
            onChange={event => set({ user: event.target.value })} /></label>}
        {ssh && <label className="terminal-field"><span>{DIALOG_COPY.auth}</span>
          <select value={draft.auth ?? 'password'} onChange={event => set({ auth: event.target.value as 'password' | 'key' })}>
            {DIALOG_COPY.authChoices.map(([value, words]) => <option key={value} value={value}>{words}</option>)}</select></label>}
        {ssh && draft.auth === 'key' && <label className="terminal-field wide"><span>{DIALOG_COPY.keyFile}</span>
          <input className="mono" value={draft.key_file ?? ''} spellCheck={false} placeholder="C:\Users\you\.ssh\id_ed25519"
            onChange={event => set({ key_file: event.target.value })} />
          <span className="small muted">{DIALOG_COPY.keyFileHint}</span></label>}
        <label className="terminal-field"><span>{DIALOG_COPY.name}</span>
          <input value={draft.name ?? ''} placeholder={(serial ? sessionAddress(draft) : address) || DIALOG_COPY.namePlaceholder}
            onChange={event => set({ name: event.target.value })} /></label>
        <label className="terminal-field"><span>{DIALOG_COPY.folder}</span>
          <select value={draft.folder ?? ''} onChange={event => set({ folder: event.target.value })}>
            <option value="">{DIALOG_COPY.noFolder}</option>
            {folders.map(item => <option key={item.id} value={item.id}>{item.name}</option>)}</select></label>
      </div>
      {ssh && <p className="small muted">{DIALOG_COPY.userHint}
        {editing && draft.id && forget && <> <button type="button" className="link-button" disabled={busy}
          onClick={() => { const id = draft.id!; void forget(id).then(() => setNote(DIALOG_COPY.forgotten), (reason: Error) => setError(reason.message)); }}>
          {DIALOG_COPY.forget}</button></>}</p>}
      {note && <p className="small" role="status">{note}</p>}
      <Disclosure title={DIALOG_COPY.more}>
        <div className="terminal-fields">
          {!serial && <ChoiceField label={DIALOG_COPY.card} value={draft.card ?? ''} choices={cards} title={DIALOG_COPY.cardHint}
            placeholder={DIALOG_COPY.cardCustom} set={card => set({ card: card.trim() })} />}
          <ChoiceField label={DIALOG_COPY.term} value={draft.term || DIALOG_COPY.termChoices[0]} placeholder={DIALOG_COPY.termChoices[0]}
            choices={DIALOG_COPY.termChoices.map(term => [term, term])} set={term => set({ term: term.trim() || undefined })} />
          {select(DIALOG_COPY.enter, 'enter', telnet ? DIALOG_COPY.telnetEnterChoices : DIALOG_COPY.enterChoices)}
          {select(DIALOG_COPY.backspace, 'backspace', DIALOG_COPY.backspaceChoices)}
          {select(DIALOG_COPY.echo, 'echo', DIALOG_COPY.echoChoices)}
          {select(DIALOG_COPY.encoding, 'encoding', DIALOG_COPY.encodingChoices)}
          {telnet && select(DIALOG_COPY.telnetMode, 'telnet_mode', DIALOG_COPY.telnetModeChoices)}
          {telnet && <ChoiceField label={DIALOG_COPY.keepAlive} value={String(draft.keepalive_s ?? 0)} numeric
            choices={DIALOG_COPY.keepAliveChoices} title={DIALOG_COPY.keepAliveHint} placeholder={DIALOG_COPY.keepAliveCustom}
            set={seconds => set({ keepalive_s: Math.max(0, Math.trunc(Number(seconds)) || 0) })} />}
        </div>
        <label className="terminal-check"><input type="checkbox" checked={!!draft.auto_reconnect}
          onChange={event => set({ auto_reconnect: event.target.checked })} />{DIALOG_COPY.autoReconnect}</label>
        {ssh && <label className="terminal-check"><input type="checkbox" checked={!!draft.legacy_algorithms}
          onChange={event => set({ legacy_algorithms: event.target.checked })} />{DIALOG_COPY.legacy}</label>}
      </Disclosure>
      {error && <p className="side-error" role="alert">{error}</p>}
      <div className="popup-actions">
        <button type="button" className="ghost" disabled={busy} onClick={close}>{DIALOG_COPY.cancel}</button>
        <button type="button" className={editing ? 'primary' : undefined} disabled={busy}
          onClick={() => run(() => save(fields()))}>{DIALOG_COPY.save}</button>
        <button type="button" className="wire" disabled={busy || !ready}
          onClick={() => run(async () => {
            const saved = await save(fields());
            set({ id: saved.id });  // a second try edits it instead of saving another
            await connect(saved);
          })}>{DIALOG_COPY.saveConnect}</button>
        {!editing && <button type="submit" className="primary wire" disabled={busy || !ready}>{DIALOG_COPY.connect}</button>}
      </div>
    </form>
  </PopupDialog>;
}
