import { Eye, EyeOff } from 'lucide-react';
import { useId, useState } from 'react';
import type { Question } from '../../../api/terminalFrames';
import { ASK_COPY } from '../../../copy/terminal';
import { PopupDialog } from '../../../ui/PopupDialog';
import type { Reply } from './HostKeyPrompt';

/** A password, passphrase or the device's own sign-in questions (TERM-40). What is typed goes
 *  to the engine once and is never kept by the page; Remember stores it in Windows. */
export function SecretPrompt({ question, target, reply }: { question: Question; target: string; reply: (answer: Reply) => void }) {
  const prompts = question.prompts?.length ? question.prompts : [{ text: 'Password', echo: false }];
  const [answers, setAnswers] = useState(() => prompts.map(() => ''));
  const [shown, setShown] = useState(() => prompts.map(prompt => prompt.echo));
  const [remember, setRemember] = useState(false);
  const [busy, setBusy] = useState(false);
  const field = useId();
  const title = question.title;
  const send = (choice: Reply['choice']) => {
    setBusy(true);
    reply(choice === 'send' ? { choice, answers, remember: remember && !!question.can_remember } : { choice });
    setAnswers(prompts.map(() => ''));
  };
  return <PopupDialog title={title} label={title} busy={busy} close={() => send('cancel')}>
    <form className="terminal-dialog terminal-ask" autoComplete="off" onSubmit={event => { event.preventDefault(); send('send'); }}>
      <p className="terminal-ask-target">{target}</p>
      {question.text && <p className={question.text.includes('refused') || question.text.startsWith('Wrong') ? 'side-error' : ''}
        role="status">{question.text}</p>}
      {prompts.map((prompt, index) => <div key={index} className="terminal-field wide">
        <label htmlFor={`${field}-${index}`}>{prompt.text.replace(/:\s*$/, '')}</label>
        <span className="terminal-secret">
          <input id={`${field}-${index}`} autoFocus={index === 0} data-autofocus={index === 0 || undefined} type={shown[index] ? 'text' : 'password'} value={answers[index]} spellCheck={false}
            autoComplete={prompt.echo ? 'username' : 'new-password'} disabled={busy}
            onChange={event => setAnswers(answers.map((value, at) => at === index ? event.target.value : value))} />
          {!prompt.echo && <button type="button" className="ghost icon" disabled={busy}
            aria-label={shown[index] ? ASK_COPY.hide : ASK_COPY.show} title={shown[index] ? ASK_COPY.hide : ASK_COPY.show}
            onClick={() => setShown(shown.map((value, at) => at === index ? !value : value))}>
            {shown[index] ? <EyeOff size={15} /> : <Eye size={15} />}</button>}
        </span></div>)}
      {question.can_remember && <label className="terminal-check"><input type="checkbox" checked={remember} disabled={busy}
        onChange={event => setRemember(event.target.checked)} />{ASK_COPY.remember}</label>}
      <div className="popup-actions">
        <button type="button" className="ghost" disabled={busy} onClick={() => send('cancel')}>{ASK_COPY.cancel}</button>
        <button type="submit" className="primary wire" disabled={busy}>{ASK_COPY.send}</button>
      </div>
    </form>
  </PopupDialog>;
}
