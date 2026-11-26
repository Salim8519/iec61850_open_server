/** Words of Find IEDs' Automatic and Specific range modes (ADR-0152). Plain English for beginners. */

export const FIND_MODE_COPY = {
  modeLabel: 'How to find IEDs',
  auto: 'Automatic',
  autoHint: 'Checks every network of your connected Ethernet and Wi-Fi cards, and this PC, by itself.',
  range: 'Specific range',
  rangeHint: 'Checks only the addresses you type, from the card you choose.',
  scanAgain: 'Scan again',
  scanAgainHint: 'Check every network again from the start.',
  find: 'Find IEDs',
  stop: 'Stop',
  networksTitle: 'Networks checked automatically',
  networksNote: 'Port 102 on every address. Virtual and VPN cards only with Include.',
  networksButton: (networks: number, addresses: number) =>
    `Networks: ${networks} · ${addresses.toLocaleString('en-US')} addresses`,
  networksHelp: 'Find IEDs checks port 102 on every address of these networks and asks each device that answers ' +
    'who it is. It sends nothing else. A card you plug in later is checked by itself. Virtual and VPN cards ' +
    'are checked only when you switch Include on.',
  include: 'Include',
  includeHint: (card: string) => `Also check the networks of ${card}. Off by default: virtual and VPN cards can reach other people's networks.`,
  notConnected: 'Not connected',
  waiting: 'Waiting to be checked',
  checking: (probed: number, total: number) => `Checking ${Math.floor((probed / Math.max(total, 1)) * 100)}%`,
  checked: (ago: string, found: number) => `${found} found · ${ago}`,
  notChecked: 'Not checked',
  rangeLabel: 'Addresses to check',
  rangePlaceholder: '172.26.0.38, 172.26.0.40-60 or 172.26.0.0/24',
  rangeHelp: 'Type one address, a range such as 172.26.0.20-60, a network up to a /20 such as 172.26.0.0/24, ' +
    'or several of them separated by commas. At most 4,096 addresses.',
  cardLabel: 'Go out from',
  cardAuto: 'Windows chooses the card',
  cardDown: (name: string) => `${name} (not connected)`,
  cardNoAddress: (name: string) => `${name} (no address)`,
  willCheck: (count: number, card: string, local: string) => {
    const amount = count === 1 ? '1 address' : `${count.toLocaleString('en-US')} addresses`;
    return local ? `Will check ${amount} from ${card} (${local}).` : `Will check ${amount}. Windows chooses the card.`;
  },
  network: 'Network',
  fullPlace: 'Tools › Find IEDs',
};

/** "just now", "2 min ago", "1 h ago" for a Unix time in seconds. Display only. */
export function agoText(at: number | null, now = Date.now() / 1000): string {
  if (at === null) return '';
  const seconds = Math.max(0, now - at);
  if (seconds < 60) return 'just now';
  if (seconds < 3600) return `${Math.floor(seconds / 60)} min ago`;
  return `${Math.floor(seconds / 3600)} h ago`;
}
