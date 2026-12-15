import { api } from './client';
import type { TabInfo } from './terminalFrames';

// Terminal REST calls (ADR-0154, Go engine only). The Python engine answers 404, so
// terminalAvailable() is false there and the tool is not listed.

export type Protocol = 'ssh' | 'telnet' | 'serial' | 'tcp';

/** A session as typed in the dialog or saved in the project. Keys from a newer build stay. */
export type SessionFields = {
  id?: string; folder?: string; name?: string; protocol: Protocol; host?: string; port?: number; user?: string;
  card?: string; term?: string; enter?: string; backspace?: string; echo?: string; encoding?: string;
  auto_reconnect?: boolean; auth?: 'password' | 'key'; key_file?: string; legacy_algorithms?: boolean;
  telnet_mode?: 'active' | 'passive'; keepalive_s?: number;
  serial_port?: string; usb_serial?: string; baud?: number; data_bits?: number; parity?: string; stop_bits?: string;
  flow?: string; dtr?: string; rts?: string;
  [key: string]: unknown;
};

export type SavedSession = SessionFields & { id: string; name: string; address?: string; problem?: string };
export type Folder = { id: string; name: string };
/** remember: this PC can keep passwords (Windows Credential Manager). */
export type SavedList = { project: string; folders: Folder[]; sessions: SavedSession[]; remember?: boolean };
export type Opened = { tab: TabInfo; token: string };
/** A serial port of this PC (TERM-44); USB adapters carry their names and serial number. */
export type SerialPortInfo = { name: string; usb: boolean; vid?: string; pid?: string; serial_number?: string; product?: string };

/** True when the engine serves the Terminal (the Go engine); never throws. A raw fetch, so the
 *  Python engine's 404 does not show the "restart ScadaBench" text. */
export async function terminalAvailable(): Promise<boolean> {
  try {
    const response = await fetch('/api/v1/terminal/tabs', {
      credentials: 'same-origin', headers: { 'X-Studio-Frontend': window.location.origin } });
    return response.status !== 404;
  } catch {
    return false;
  }
}

export const terminalApi = {
  tabs: () => api<{ tabs: TabInfo[]; protocols?: string[] }>('/terminal/tabs'),
  open: (session: SessionFields) => api<Opened>('/terminal/tabs', 'POST', { session }),
  close: (tab: string) => api<{ closed: boolean }>(`/terminal/tabs/${encodeURIComponent(tab)}`, 'DELETE'),
  saved: () => api<SavedList>('/terminal/saved'),
  saveSession: (session: SessionFields) => session.id
    ? api<{ session: SavedSession }>(`/terminal/saved/sessions/${encodeURIComponent(session.id)}`, 'PUT', session)
    : api<{ session: SavedSession }>('/terminal/saved/sessions', 'POST', session),
  deleteSession: (id: string) => api<{ deleted: boolean }>(`/terminal/saved/sessions/${encodeURIComponent(id)}`, 'DELETE'),
  saveFolder: (name: string, id?: string) => id
    ? api<{ folder: Folder }>(`/terminal/saved/folders/${encodeURIComponent(id)}`, 'PUT', { name })
    : api<{ folder: Folder }>('/terminal/saved/folders', 'POST', { name }),
  ports: () => api<{ ports: SerialPortInfo[]; problem?: string }>('/terminal/ports'),
  forgetSecret: (id: string) =>
    api<{ forgotten: boolean }>(`/terminal/saved/sessions/${encodeURIComponent(id)}/secret`, 'DELETE'),
  deleteFolder: (id: string) =>
    api<{ deleted: boolean; sessions: number }>(`/terminal/saved/folders/${encodeURIComponent(id)}`, 'DELETE'),
};

/** A new socket token for an open tab, or null when the engine no longer has it (it restarted). */
export async function attachToken(tab: string): Promise<string | null> {
  const response = await fetch(`/api/v1/terminal/tabs/${encodeURIComponent(tab)}/attach`, {
    method: 'POST', credentials: 'same-origin', headers: { 'X-Studio-Frontend': window.location.origin } });
  if (response.status === 404) return null;
  if (!response.ok) throw new Error(`Attach failed (${response.status})`);
  return ((await response.json()) as { token: string }).token;
}
