import { api } from './client';
import type { ScanStatus } from './tools';

/** One network of one card (change 0248). `scan` can be searched; `down` is a card that is not
 *  connected and `empty` the ScadaBench Lab card while no IED runs: Search then says why. */
export type ScanNetwork = { key: string; card: string; card_name: string; kind: string; own: string; range: string;
  count: number; state: 'scan' | 'down' | 'empty'; note: string };
/** `usable`: the card has an address a scan or connection can go out from (not only link-local). */
export type ScanCard = { guid: string; name: string; kind: string; status: string; addresses: string[]; usable: boolean };
export type FindSettings = { range: string; port: number; choice: string; network?: string; specific?: string;
  card?: string };
/** Every network of every card, the one chosen when the page opens (decided by the engine), the
 *  cards for typed addresses and the remembered settings. */
export type ScanNetworks = { networks: ScanNetwork[]; cards: ScanCard[]; chosen: string; settings: FindSettings };
export type RangePlan = { count: number; first: string; last: string; port: number; local: string; card_name: string };
/** The Network list's last entry: type the addresses instead of choosing a network. */
export const TYPED_ADDRESSES = 'range';

export const findApi = {
  networks: (refresh = false) => api<ScanNetworks>(`/tools/scan/networks${refresh ? '?refresh=1' : ''}`),
  search: (network: string, port: number) => api<ScanStatus>('/tools/scan/network', 'POST', { network, port }),
  plan: (range: string, port: number, card: string) => api<RangePlan>('/tools/scan/plan', 'POST', { range, port, card }),
  range: (range: string, port: number, card: string) => api<ScanStatus>('/tools/scan/range', 'POST', { range, port, card }),
};
