import { useState } from 'react';
import { FileUp } from 'lucide-react';
import { ReimportIedDialog } from './ReimportIedDialog';

/** Re-import a newer CID of one IED (ADR-0150) from the device header, beside Delete (change 0243).
 *  The dialog shows what changes before anything is applied; the run must be stopped. */
export function ReimportIed({ iedId, iedName, disabled, perform, prepare }: {
  iedId: string; iedName: string; disabled: boolean;
  perform: (task: () => Promise<unknown>) => Promise<void>; prepare: () => Promise<void>;
}) {
  const [open, setOpen] = useState(false);
  const reason = disabled ? 'Stop the run to re-import' :
    `Re-import a newer CID of ${iedName}: it keeps its settings and links, and you see what changes first`;
  return <>
    <button className="ghost" disabled={disabled} title={reason} onClick={() => setOpen(true)}>
      <FileUp size={18} />Re-import CID</button>
    {open && <ReimportIedDialog iedId={iedId} iedName={iedName} close={() => setOpen(false)}
      perform={perform} prepare={prepare} />}
  </>;
}
