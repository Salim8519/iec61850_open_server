import { useState } from 'react';
import type { Question } from '../../../api/terminalFrames';
import { ASK_COPY } from '../../../copy/terminal';
import { PopupDialog } from '../../../ui/PopupDialog';

export type Reply = { choice: 'trust' | 'once' | 'replace' | 'send' | 'cancel'; answers?: string[]; remember?: boolean };

/** First contact or a changed SSH host key (TERM-41). A changed key has Don't connect as the
 *  focused choice; nothing reaches the device until the user picks. */
export function HostKeyPrompt({ question, target, reply }: { question: Question; target: string; reply: (answer: Reply) => void }) {
  const [busy, setBusy] = useState(false);
  const changed = question.kind === 'hostkey_changed';
  const title = changed ? ASK_COPY.changedTitle : ASK_COPY.newKeyTitle;
  const pick = (choice: Reply['choice']) => { setBusy(true); reply({ choice }); };
  return <PopupDialog title={title} label={title} busy={busy} close={() => pick('cancel')}>
    <div className="terminal-ask" data-kind={question.kind}>
      {changed && <p className="side-error terminal-ask-warning" role="alert">⚠ {ASK_COPY.changedText}</p>}
      {!changed && <p>{ASK_COPY.newKeyText}</p>}
      <dl className="terminal-key">
        <dt>Device</dt><dd>{target}</dd>
        <dt>{ASK_COPY.key(question.key_type ?? '')}</dt><dd><code>{question.fingerprint}</code></dd>
        {(question.known ?? []).map(known => <div key={known} className="terminal-key-row">
          <dt>{ASK_COPY.trusted}</dt><dd><code>{known}</code></dd></div>)}
      </dl>
      <div className="popup-actions">
        {changed ? <>
          <button type="button" className="ghost" disabled={busy} onClick={() => pick('once')}>{ASK_COPY.once}</button>
          <button type="button" className="danger wire" disabled={busy} onClick={() => pick('replace')}>{ASK_COPY.replace}</button>
          <button type="button" className="primary" disabled={busy} autoFocus data-autofocus onClick={() => pick('cancel')}>{ASK_COPY.dontConnect}</button>
        </> : <>
          <button type="button" className="ghost" disabled={busy} onClick={() => pick('cancel')}>{ASK_COPY.cancel}</button>
          <button type="button" className="wire" disabled={busy} onClick={() => pick('once')}>{ASK_COPY.once}</button>
          <button type="button" className="primary wire" disabled={busy} autoFocus data-autofocus onClick={() => pick('trust')}>{ASK_COPY.trust}</button>
        </>}
      </div>
    </div>
  </PopupDialog>;
}
