/** Words of the engine's Windows file windows, dropping files on the window (ADR-0156) and the
 *  data folder in Settings › About (ADR-0157). */
export const FILE_COPY = {
  openWaiting: 'Choose the file in the Windows window.',
  saveWaiting: 'Choose where to save the copy in the Windows window.',
  waitingHint: 'ScadaBench waits until you pick or cancel there.',
  drop: 'Drop the file to open it',
  dropKinds: 'CID, ICD, SCD, IID or ScadaBench project (.scadabench)',
  dropRunning: 'Stop the IEDs before you open a file.',
  dropBusy: 'ScadaBench is still working. Drop the file again when it is done.',
  dropDialog: 'Close the open window first, then drop the file again.',
  dropOne: 'Drop one file at a time.',
  dropWrong: (name: string) => `${name} is not a file ScadaBench opens. Drop a CID, ICD, SCD, IID or .scadabench project file.`,
  dataFolder: 'Data folder',
  dataFolderNote: 'Your open project, settings and logs are kept in the data folder above. ' +
    'Every copy of ScadaBench on this PC uses it, so each opens the project you had open last.',
};
