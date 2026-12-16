/** The engine's own Windows Open and Save windows (ADR-0156) and the data folder (ADR-0157).
 *
 * A company policy can turn the browser's file chooser off (AllowFileSelectionDialogs): then a
 * click on Open does nothing at all. The Go engine on Windows shows the standard Windows windows
 * itself, which that policy does not reach. GET /api/v1/files says whether it can; the frozen
 * Python engine answers 404 and the page keeps the browser's chooser. The request is a raw fetch,
 * not api(), so that 404 never shows the "restart ScadaBench" text. */
import { apiResponse, api } from './client';

export type FilePlaces = { dialogs: boolean; data_folder: string };

let places: FilePlaces | null = null;
let loading: Promise<FilePlaces | null> | null = null;

/** What the engine offers, asked once per page; null on the Python engine or any error. */
export function loadFilePlaces(): Promise<FilePlaces | null> {
  loading ??= fetch('/api/v1/files', { credentials: 'same-origin', headers: { 'X-Studio-Frontend': window.location.origin } })
    .then(async response => {
      if (!response.ok) return null;
      const data = await response.json() as Partial<FilePlaces>;
      places = { dialogs: data.dialogs === true, data_folder: typeof data.data_folder === 'string' ? data.data_folder : '' };
      return places;
    })
    .catch(() => null)
    .then(result => { if (!result) loading = null; return result; });  // asked again next time
  return loading;
}

/** True once the engine said it shows the Windows windows. Read at the click itself, so the
 *  browser's chooser (which needs the click) is still used when the answer is not in yet. */
export function engineWindows(): boolean {
  return places?.dialogs === true;
}

// While a Windows window is open the page says so (FileWindowNote).
let open: 'open' | 'save' | null = null;
const listeners = new Set<() => void>();
const announce = (next: typeof open) => { open = next; listeners.forEach(listener => listener()); };
export const fileWindowOpen = () => open;
export function subscribeFileWindow(listener: () => void): () => void {
  listeners.add(listener);
  return () => { listeners.delete(listener); };
}

/** The Windows Open window: the picked files, or none when the user cancelled. */
export async function openWithEngine(accept: string, title: string, multiple: boolean): Promise<File[]> {
  announce('open');
  try {
    const response = await apiResponse('/files/open', 'POST', { accept, title, multiple });
    if (response.status === 204) return [];
    const form = await response.formData();
    const names = JSON.parse(String(form.get('names') ?? '[]')) as string[];
    return form.getAll('file').map((part, index) =>
      new File([part as Blob], names[index] ?? `file ${index + 1}`, { type: (part as Blob).type }));
  } finally {
    announce(null);
  }
}

/** The Windows Save window for a copy of the project; the engine writes the file itself. */
export async function saveProjectWithEngine(name: string): Promise<'saved' | 'cancelled'> {
  announce('save');
  try {
    const answer = await api<{ saved: boolean }>('/files/save-project', 'POST', { name });
    return answer.saved ? 'saved' : 'cancelled';
  } finally {
    announce(null);
  }
}
