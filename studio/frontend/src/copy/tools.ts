// Wording for the Tools place. Each tool card lists only a tool that is built and usable;
// planned tools are specified in docs/specs/proposed/ and appear here once delivered.
export type ToolId = 'explorer' | 'find' | 'gateway' | 'snmp' | 'terminal' | 'traffic';

export type ToolCard = { id: ToolId; name: string; line: string; hint: string };

export const TOOLS: ToolCard[] = [
  { id: 'explorer', name: 'IED Explorer',
    line: 'Connect to any IED by address, browse its data, watch live values and send commands.',
    hint: 'An IEC 61850 client. Type an IP address: Explorer opens the data model and watches the key points by itself. Add any value to the watch list, and operate a breaker or switch after one confirmation.' },
  { id: 'find', name: 'Find IEDs',
    line: 'Scan a network for IEC 61850 devices and see who they are.',
    hint: 'Checks every address of a network for port 102, then asks each device for its vendor, model and firmware. Open any result straight in IED Explorer.' },
  { id: 'gateway', name: 'SCADA gateway & master',
    line: 'Be the station gateway for your SCADA, or be the SCADA master for your gateway or RTU.',
    hint: 'Station gateway: ScadaBench serves your IEDs to SCADA over IEC 104, Modbus TCP or DNP3. SCADA master: it connects to a gateway or RTU, finds every point by itself and sends commands after a confirmation.' },
  { id: 'snmp', name: 'SNMP devices',
    line: 'Simulate network devices such as switches and GPS clocks, or read any SNMP device.',
    hint: 'SNMP is how switches, GPS clocks and UPS units report their health. Simulate devices plays them in v1, v2c and v3 and sends their traps. Read devices reads any device, names its values from MIBs and receives traps.' },
  { id: 'terminal', name: 'Terminal',
    line: 'Sign in to switches, relays, RTUs and consoles over SSH, Telnet, serial or raw TCP.',
    hint: 'A commissioning terminal like PuTTY. Sessions are saved in the project with address and protocol, never passwords. They run inside ScadaBench: a page reload never drops them, and every key is sent once.' },
  { id: 'traffic', name: 'GOOSE & Sampled Values traffic',
    line: 'See which GOOSE and Sampled Values messages are really on the network.',
    hint: 'Checks every GOOSE block and Sampled Values stream of your project against what really arrives. GOOSE needs nothing extra; Sampled Values need the free Npcap driver and a lab network.' },
];

/** The "?" next to a tool's title: what the tool is, in the words of its card. */
export const toolHelp = (card: ToolCard) => `${card.line} ${card.hint}`;

export const TOOLS_COPY = {
  intro: 'Handy helpers for testing and commissioning. Pick a tool; All tools returns to this list.',
  back: 'All tools',
  whatIsThis: 'What is this?',
  settingsLink: 'GOOSE and Sampled Values traffic now has its own place under Tools.',
  openTraffic: 'Open traffic in Tools',
};

export const EXPLORER_COPY = {
  intro: 'Type the address of an IED (or a simulated one while Run is on) and press Connect. Explorer opens the key points by itself and keeps them updated. It never takes a report block, and it sends a command only after you confirm it.',
  address: 'IED address', port: 'Port', connect: 'Connect', disconnect: 'Disconnect',
  readOnly: 'Connected',
  treeTitle: 'Data model', treeHint: 'Open a logical device, then a logical node. Each level loads only when you open it, so even large IEDs open quickly.',
  filter: 'Filter logical nodes', pickNode: 'Pick a logical node on the left to see its data.',
  objectsHint: 'Open a data object to see its values. Open objects refresh by themselves every 2 seconds.',
  readAll: 'Read all now', readAllHint: 'Read every open data object again now. Open objects also refresh by themselves every 2 seconds.',
  autoPaused: 'Refreshing paused because the IED did not answer. Press Read all now to try again.',
  datasets: 'Datasets', reports: 'Report blocks',
  reportsHint: 'Report blocks are listed only. Explorer never enables or reserves them, so SCADA and gateways keep theirs.',
  views: 'Node or watch list', nodeTab: 'Logical node',
  watchTitle: 'Watch list', watchEmpty: 'Nothing watched yet. Press + next to any value to add it here.',
  watchHint: 'Values refresh at the chosen interval while Watch is on. Export saves them as a CSV file.',
  start: 'Start watching', stop: 'Stop watching', readOnce: 'Read now', exportCsv: 'Export CSV', clear: 'Clear', clearWatch: 'Clear the watch list',
  more: 'More', moreWatch: 'More watch list actions',
  searchAttributes: 'Search data objects and attributes', filterAttributes: 'Filter data attributes',
  noAttributes: 'No data attribute matches the filter. Press Clear to see everything.',  every: 'Refresh every', everyShort: 'Every',
  noMatch: 'Nothing matches the filter. Press Clear to see everything.',
  notConnected: 'Connect to an IED to see its data model here',
  command: 'Command:', cancel: 'Cancel', nowReads: 'The device now reads:',
  confirmTitle: (label: string, reference: string, host: string) => `Send "${label}" to ${reference} on ${host}?`,
  confirmHint: 'This operates the device for real, using its own control model (select before operate when it asks for it). Make sure it is safe to switch.',
  send: (label: string) => `Yes, send ${label}`,
};

export const FIND_COPY = {
  port: 'Port',
  emptyTitle: 'Found devices appear here',
  emptyHint: 'Find IEDs checks your networks by itself, or press Find IEDs in Specific range. Every device that answers on the port is listed with its address, vendor, model, firmware and logical devices, ready to open in IED Explorer.',
  inProject: 'Already in this project',
  noMatch: 'No device matches the filter. Press Clear to see every result.',
  open: 'Open in Explorer', none: 'No device answered. Check the cable, the card and that the devices are switched on.',
  addHint: 'To test with one of these devices in a project, import its CID/SCD in Devices and choose "Connect to real device".',
  noneThisPc: 'No simulated IED answered. Press Run so the simulated IEDs answer on 127.50.0.x, then scan again.',
};

/** What to do when a scan found nothing: on This PC (127.x) the advice is Run, not the cable (change 0177). */
export const noneFound = (range: string) => range.trim().startsWith('127.') ? FIND_COPY.noneThisPc : FIND_COPY.none;
