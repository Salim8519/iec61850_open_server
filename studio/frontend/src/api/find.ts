import { api } from './client';
import type { ScanStatus } from './tools';

/** One network the Go engine may scan in the Automatic mode (ADR-0152). `scan` is scanned by itself,
 *  `off` is a virtual/VPN card the user has not included, `down` is a card that is not connected. */
export type ScanNetwork = { key: string; card: string; card_name: string; kind: string; own: string; range: string;
  count: number; state: 'scan' | 'off' | 'down'; note: string;
  /** A virtual or VPN card: scanned only after the user switches Include on. */
  optional: boolean };
/** `usable`: the card has an address a scan or connection can go out from (not only link-local). */
export type ScanCard = { guid: string; name: string; kind: string; status: string; addresses: string[]; usable: boolean };
export type FindMode = 'auto' | 'range';
export type FindSettings = { range: string; port: number; choice: string; mode?: FindMode; specific?: string;
  card?: string; include?: string[] };
/** The automatic plan, the cards for the pickers, a signature that changes when the scanned networks
 *  change (a card plugged in), and the remembered settings. */
export type ScanNetworks = { networks: ScanNetwork[]; cards: ScanCard[]; signature: string; settings: FindSettings };
export type RangePlan = { count: number; first: string; last: string; port: number; local: string; card_name: string };

export const findApi = {
  networks: (refresh = false) => api<ScanNetworks>(`/tools/scan/networks${refresh ? '?refresh=1' : ''}`),
  include: (card: string, include: boolean) => api<ScanNetworks>('/tools/scan/include', 'PUT', { card, include }),
  mode: (mode: FindMode) => api<FindSettings>('/tools/scan/mode', 'PUT', { mode }),
  auto: (port: number, newOnly = false) => api<ScanStatus>('/tools/scan/auto', 'POST', { port, new_only: newOnly }),
  plan: (range: string, port: number, card: string) => api<RangePlan>('/tools/scan/plan', 'POST', { range, port, card }),
  range: (range: string, port: number, card: string) => api<ScanStatus>('/tools/scan/range', 'POST', { range, port, card }),
};
