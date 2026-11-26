/** Words of the two-way button (ADR-0151, ADR-0153): a general Off/On control drawn as two halves. */

/** Label pairs a beginner picks from; Off is double point 01 (sends false), On is 10 (sends true). */
export const TWO_WAY_PRESETS = [
  { off: 'Off', on: 'On' },
  { off: 'Out', on: 'In' },
  { off: 'Remote', on: 'Local' },
  { off: 'Manual', on: 'Auto' },
  { off: 'Unblocked', on: 'Blocked' },
  { off: 'Disabled', on: 'Enabled' },
] as const;

export const TWO_WAY_COPY = {
  labelsTitle: 'Words on the two halves',
  custom: 'My own words',
  offLabel: 'Left half (Off)',
  onLabel: 'Right half (On)',
  labelsHint: 'Left is Off, right is On. Each half can have its own point and its own command, or both ' +
    'share one double point (Off 01, On 10) and one double command. Up to 12 letters each.',
  startTitle: 'When the project starts',
  moving: 'Moving (00)',
  bad: 'Bad state (11)',
  awaiting: 'Awaiting state',
  notMapped: 'Not mapped',
  halfHint: (word: string) => `Click to set ${word}`,
  halfCommandHint: (word: string) => `Click to send ${word} to the IED`,
  stoppedHint: 'Run the IEDs, then click a half to switch it.',
  noLink: 'Pick the state points or a command first.',
  noHalfCommand: (word: string) => `No command is linked to ${word}. Choose one in Command goes to.`,
  onePoint: 'One double point',
  twoPoints: (off: string, on: string) => `Two single points: ${off} and ${on}`,
  halfPoint: (word: string) => `${word} point`,
  commandType: 'Command type',
  twoCommands: 'Two single commands (SPC), one per half',
  oneCommand: 'One double command (DPC)',
  noCommand: 'No command',
  halfCommand: (word: string) => `${word} command`,
  halfCommandNote: (off: string, on: string) => `Clicking ${off} sends true to the ${off} command; clicking ${on} ` +
    `sends true to the ${on} command.`,
  keepDouble: 'The double command stays until you choose a single command.',
  keepPair: 'The single commands stay until you choose the double command.',
  latchHint: 'No command is linked, so this sets the simulated state point straight away.',
};
