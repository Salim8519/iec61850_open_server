/** "Browse…" for a hidden file input (ADR-0156): the engine's Windows Open window when it offers
 *  one, else the browser's chooser. The picked files reach the input's own onChange either way,
 *  so what happens after picking is the same code. A problem is shown in the app's error banner. */
import type { MouseEvent } from 'react';
import { engineWindows, openWithEngine } from '../api/files';

/** The event App listens for to show what went wrong with a Windows window. */
export const FILE_PROBLEM_EVENT = 'studio-file-problem';

export function chooseFile(input: HTMLInputElement | null, title?: string): void {
  if (!input || input.disabled) return;
  if (!engineWindows()) { input.click(); return; }
  title ||= input.getAttribute('aria-label') || input.title || 'Open a file';
  openWithEngine(input.accept, title, input.multiple).then(files => {
    if (!files.length || !input.isConnected) return;
    const list = new DataTransfer();
    files.forEach(file => list.items.add(file));
    input.files = list.files;
    input.dispatchEvent(new Event('change', { bubbles: true }));
  }).catch((reason: unknown) => {
    const message = reason instanceof Error ? reason.message : String(reason);
    window.dispatchEvent(new CustomEvent(FILE_PROBLEM_EVENT, { detail: message }));
  });
}

/** onClick of a <label className="button"> around a file input: the browser opens its chooser
 *  from the label by itself; with the engine's window that is stopped and the window opened. */
export function labelChoose(event: MouseEvent<HTMLLabelElement>): void {
  if (!engineWindows()) return;
  const input = event.currentTarget.querySelector('input[type="file"]');
  if (!(input instanceof HTMLInputElement)) return;
  event.preventDefault();
  chooseFile(input, event.currentTarget.textContent?.trim());
}
