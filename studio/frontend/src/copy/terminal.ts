// Words of Tools › Terminal (ADR-0154, docs/specs/proposed/terminal.md).
import type { Adapter } from '../api/network';
import type { Protocol } from '../api/terminal';

export const PROTOCOLS: { id: Protocol; name: string; badge: string; port?: number; line: string }[] = [
  { id: 'ssh', name: 'SSH', badge: 'SSH', port: 22, line: 'Encrypted sign-in to switches, routers, Linux and relays' },
  { id: 'telnet', name: 'Telnet', badge: 'TEL', port: 23, line: 'Plain sign-in used by older relays, RTUs and switches' },
  { id: 'serial', name: 'Serial', badge: 'COM', line: 'A COM port or USB adapter to a console or relay front port' },
  { id: 'tcp', name: 'Raw TCP', badge: 'TCP', line: 'Bytes to a TCP port unchanged, such as a terminal server' },
];

export const protocolBadge = (protocol: string) => PROTOCOLS.find(item => item.id === protocol)?.badge ?? protocol.toUpperCase();

type Addressed = { protocol: string; host?: string; port?: number; user?: string; serial_port?: string; baud?: number;
  data_bits?: number; parity?: string; stop_bits?: string };

/** A serial line as shown: "COM3 · 9600 8N1" (the engine's saved.SerialLine.Label). */
export const serialLabel = (line: Addressed) => line.serial_port
  ? `${line.serial_port} · ${line.baud || 9600} ${line.data_bits || 8}${(line.parity || 'none')[0].toUpperCase()}${line.stop_bits || '1'}`
  : '';

/** The address a session shows everywhere (TERM-05): user@host:port, host:port, COM3 · 9600 8N1. */
export function sessionAddress(session: Addressed) {
  if (session.protocol === 'serial') return serialLabel(session);
  const host = session.host?.includes(':') ? `[${session.host}]` : session.host ?? '';
  const port = session.port ?? PROTOCOLS.find(item => item.id === session.protocol)?.port;
  const address = port ? `${host}:${port}` : host;
  return session.user && session.protocol === 'ssh' ? `${session.user}@${address}` : address;
}

/** State in words with a symbol (TERM-06): colour is never the only sign. */
export const STATE_WORDS: Record<string, { words: string; symbol: string }> = {
  connecting: { words: 'Connecting', symbol: '◌' },
  connected: { words: 'Connected', symbol: '●' },
  closed: { words: 'Closed', symbol: '○' },
  failed: { words: 'Failed', symbol: '✕' },
  waiting: { words: 'Waiting', symbol: '⧖' },
};

/** What the page prints in the terminal when input was not sent (TERM-31). */
export const REFUSED_WORDS: Record<string, string> = {
  old_connection: 'Not sent: that was typed for an earlier connection',
  not_connected: 'Not connected: not sent',
  view_only: 'View only: not sent',
  not_sent: 'Not sent: the connection ended first',
};

export const TERMINAL_COPY = {
  sessions: 'Sessions',
  newSession: 'New session',
  newFolder: 'New folder',
  filter: 'Filter sessions',
  fold: 'Fold the sessions list',
  unfold: 'Show the sessions list',
  savedIn: (project: string) => `Saved in the project "${project}"`,
  noSessions: 'No saved sessions yet. Press New session, or Connect without saving.',
  noMatch: 'No session matches the filter.',
  unsorted: 'Not in a folder',
  open: 'Connect', edit: 'Edit', duplicate: 'Duplicate', remove: 'Delete',
  rename: 'Rename', folderName: 'Folder name', moveTo: 'Folder',
  deleteSession: (name: string) => `Delete the saved session "${name}"? Ctrl+Z brings it back.`,
  deleteFolder: (name: string, count: number) => count
    ? `Delete the folder "${name}" and its ${count} session${count === 1 ? '' : 's'}? Ctrl+Z brings them back.`
    : `Delete the empty folder "${name}"?`,
  noTabs: 'No session is open',
  noTabsHint: 'Double-click a saved session, or press New session to connect to a device.',
  closeTab: 'Close this session',
  tabsLabel: 'Open sessions',
  reconnect: 'Reconnect', disconnect: 'Disconnect', viewOnly: 'View only', sendBreak: 'Send Break',
  viewOnlyHint: 'Show output but send nothing you type, so a live device cannot be changed by mistake.',
  find: 'Find', copyAll: 'Copy all', clear: 'Clear screen',
  copy: 'Copy', paste: 'Paste', selectAll: 'Select all',
  reconnectHint: 'Press Enter or R to connect again.',
  retrying: (seconds: number) => `Reconnecting by itself in ${seconds} s`,
  retryNote: 'Reconnecting by itself after a countdown. Disconnect stops it.',
  stopRetry: 'Stop',
  linkRetrying: 'Connection to ScadaBench lost, trying again…',
  linkElsewhere: 'This session is open in another ScadaBench window. Close it there, or press Show here.',
  showHere: 'Show here',
  linkGone: 'ScadaBench restarted: this session ended. Open it again from the list.',
  skipped: (count: number) => `[${count.toLocaleString('en-US')} bytes of older output were not kept]`,
  tooMuchTyped: 'Too much input is waiting to be sent. Wait for the device to take it.',
  fullPlace: 'Terminal',
  waiting: 'Starting the terminal…',
  notAvailable: 'The Terminal needs the ScadaBench engine of this version.',
};

export const DIALOG_COPY = {
  newTitle: 'New session', editTitle: 'Edit session',
  protocol: 'Protocol',
  host: 'Device address', hostHint: 'IP address or device name, such as 10.10.1.22',
  port: 'Port', user: 'User name', userHint: 'You are asked for the password when you connect; it is never saved in the project.',
  name: 'Name', namePlaceholder: 'Bay 1 switch',
  folder: 'Folder', noFolder: 'No folder',
  more: 'Terminal settings',
  card: 'Connect from', cardHint: 'An address of this PC to leave from. Empty lets Windows choose.',
  term: 'Terminal type', enter: 'Enter sends', backspace: 'Backspace sends', echo: 'Local echo', encoding: 'Characters',
  autoReconnect: 'Reconnect by itself after the connection is lost (counts down first)',
  auth: 'Sign in with', authChoices: [['password', 'Password'], ['key', 'Key file']] as [string, string][],
  keyFile: 'Key file', keyFileHint: 'Full path of an OpenSSH private key on this PC, such as C:\\Users\\you\\.ssh\\id_ed25519. PuTTY .ppk files: export them with PuTTYgen first.',
  legacy: 'Allow old algorithms (weak encryption) for old devices that need them',
  telnetMode: 'Telnet start',
  telnetModeChoices: [['active', 'Active'], ['passive', 'Passive: wait for the device']] as [string, string][],
  keepAlive: 'Keep-alive', keepAliveCustom: 'Seconds between NOPs, 0 to 3600',
  keepAliveChoices: [['0', 'Off'], ['30', '30 s'], ['60', '1 min'], ['120', '2 min'], ['300', '5 min']] as [string, string][],
  custom: 'Custom…', automatic: 'Automatic', cardCustom: 'An address of this PC, such as 10.10.1.100',
  termChoices: ['xterm-256color', 'xterm', 'vt100', 'vt220', 'ansi', 'linux'],
  /** Known ports per protocol, the protocol's own first: terminal servers often use 2001, 4001 and 10001. */
  portChoices: { ssh: [22, 2222], telnet: [23, 2001, 4001, 10001], tcp: [2001, 4001, 10001, 23] } as Record<string, number[]>,
  keepAliveHint: 'Sends a Telnet NOP this often so firewalls keep a quiet connection open.',
  forget: 'Forget remembered password', forgotten: 'The remembered password was removed from this PC.',
  connect: 'Connect', save: 'Save', saveConnect: 'Save and connect', cancel: 'Cancel',
  notBuilt: (name: string) => `${name} comes in a later update of ScadaBench.`,
  enterChoices: [['cr', 'CR'], ['crlf', 'CR LF'], ['lf', 'LF']] as [string, string][],
  telnetEnterChoices: [['cr', 'CR NUL'], ['crlf', 'CR LF'], ['lf', 'LF']] as [string, string][],
  backspaceChoices: [['del', 'DEL'], ['bs', 'Ctrl+H']] as [string, string][],
  echoChoices: [['auto', 'Automatic'], ['on', 'On'], ['off', 'Off']] as [string, string][],
  encodingChoices: [['utf-8', 'UTF-8'], ['latin-1', 'Latin-1'], ['cp437', 'CP437 (old DOS)']] as [string, string][],
};

export const PASTE_COPY = {
  title: 'Paste several lines?',
  lines: (count: number, target: string) => `You are pasting ${count} line${count === 1 ? '' : 's'} into ${target}. Each line runs as a command.`,
  control: 'The text also holds control characters.',
  send: 'Paste', cancel: 'Cancel',
};

/** Questions asked while connecting (TERM-40, TERM-41). */
export const ASK_COPY = {
  newKeyTitle: 'First connection to this device',
  newKeyText: 'ScadaBench has not seen this device before. Check the key fingerprint with the device or its documentation before you trust it.',
  changedTitle: 'The device key has changed',
  changedText: 'This device shows a different key from the one trusted before. It may have been replaced or reset, or another machine may be answering in its place. Nothing has been sent to it.',
  trusted: 'Key trusted before',
  key: (type: string) => `${type} key`,
  trust: 'Trust and connect', once: 'Connect once', replace: 'Replace the key and connect', dontConnect: "Don't connect",
  send: 'Sign in', cancel: 'Cancel',
  remember: 'Remember on this PC (Windows Credential Manager, never in the project)',
  show: 'Show', hide: 'Hide',
  weak: 'Weak encryption',
  weakHint: 'This connection uses an old algorithm allowed by the session. Others on the network may be able to read it.',
};

/** Serial port and line words (TERM-44, TERM-25). */
export const SERIAL_COPY = {
  port: 'Serial port', refresh: 'Look for ports again',
  noPorts: 'No serial ports found. Plug in the adapter and look again, or type the port name.',
  adapter: (product: string, serial?: string) => serial
    ? `${product} · serial number ${serial}: found again by this number if Windows gives it another COM port`
    : `${product}: no USB serial number, so it is found again by its port name`,
  typed: 'Not in the list now: ScadaBench opens it by this name.',
  baud: 'Speed (baud)', dataBits: 'Data bits', parity: 'Parity', stopBits: 'Stop bits', flow: 'Flow control',
  dtr: 'DTR', rts: 'RTS',
  bauds: [300, 1200, 2400, 4800, 9600, 19200, 38400, 57600, 115200, 230400, 460800, 921600],
  baudCustom: 'Any speed from 50 to 4000000',
  dataBitsChoices: [['8', '8'], ['7', '7'], ['6', '6'], ['5', '5']] as [string, string][],
  parityChoices: [['none', 'None'], ['odd', 'Odd'], ['even', 'Even'], ['mark', 'Mark'], ['space', 'Space']] as [string, string][],
  stopBitsChoices: [['1', '1'], ['1.5', '1.5'], ['2', '2']] as [string, string][],
  flowChoices: [['none', 'None'], ['xonxoff', 'XON/XOFF']] as [string, string][],
  levelChoices: [['on', 'On'], ['off', 'Off']] as [string, string][],
  stopWaiting: 'Stop waiting',
};

/** The known ports of a protocol as list choices, its own port first. */
export const portChoices = (protocol: string): [string, string][] =>
  (DIALOG_COPY.portChoices[protocol] ?? []).map(port => [String(port), String(port)]);

/** "Connect from" choices (TERM-46): Automatic, then this PC's IPv4 addresses as "Card · address".
 *  Addresses ScadaBench keeps for simulated IEDs (skip as source) and link-local ones are left out. */
export const cardChoices = (adapters: Adapter[]): [string, string][] => [['', DIALOG_COPY.automatic],
  ...adapters.flatMap(adapter => adapter.addresses
    .filter(item => !item.skip_as_source && /^\d+\.\d+\.\d+\.\d+$/.test(item.ip) && !item.ip.startsWith('169.254.'))
    .map(item => [item.ip, `${adapter.name} · ${item.ip}`] as [string, string]))];
