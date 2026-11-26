/** Words of Find IEDs (ADR-0152, change 0248): choose a network card, press Search. Plain English. */

export const FIND_MODE_COPY = {
  networkLabel: 'Network card',
  /** One entry of the Network list: the card, then its network, its IEDs or why it cannot be searched. */
  networkOption: (network: { card_name: string; range: string; count: number; state: string; kind: string }) => {
    if (network.state === 'down') return `${network.card_name} · ${network.range} · not connected`;
    if (network.state === 'empty') return `${network.card_name} · no IEDs running (press Run)`;
    if (network.kind === 'virtual_lab' || network.kind === 'this_pc') return `${network.card_name} · ${network.range}`;
    return `${network.card_name} · ${network.range} (${network.count.toLocaleString('en-US')} addresses)`;
  },
  typeAddresses: 'Type addresses…',
  search: 'Search',
  stop: 'Stop',
  searchHelp: 'Choose a network card and press Search. ScadaBench checks port 102 on every address of that ' +
    'network and asks each device that answers who it is. It sends nothing else, and nothing is checked until ' +
    'you press Search. "Type addresses…" checks only the addresses you type.',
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
