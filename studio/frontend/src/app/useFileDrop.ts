import { useEffect, useRef, useState } from 'react';
import { FILE_COPY } from '../copy/files';
import { opensFile } from '../state/projectFile';

/** Drop a CID, SCD or project file from Explorer on the window to open it (ADR-0156). No file
 *  window is needed, so a company policy that turns the browser's chooser off does not matter.
 *  A file dropped anywhere never makes the window leave ScadaBench for the file. blocked says
 *  why a file cannot be opened now (IEDs running, busy, a window open); fail shows the words.
 *  Answers whether files are being dragged over the window. */
export function useFileDrop(open: (file: File) => void, blocked: () => string | null, fail: (message: string) => void): boolean {
  const [dragging, setDragging] = useState(false);
  const latest = useRef({ open, blocked, fail });
  latest.current = { open, blocked, fail };
  useEffect(() => {
    let depth = 0;
    const carriesFiles = (event: DragEvent) => !!event.dataTransfer && Array.from(event.dataTransfer.types).includes('Files');
    const enter = (event: DragEvent) => {
      if (!carriesFiles(event)) return;
      depth += 1;
      setDragging(true);
    };
    const leave = (event: DragEvent) => {
      if (!carriesFiles(event)) return;
      depth = Math.max(0, depth - 1);
      if (depth === 0) setDragging(false);
    };
    const over = (event: DragEvent) => {
      if (!carriesFiles(event)) return;
      event.preventDefault();  // a drop here is ours, not a page change
      event.dataTransfer!.dropEffect = latest.current.blocked() ? 'none' : 'copy';
    };
    const drop = (event: DragEvent) => {
      if (!carriesFiles(event)) return;
      event.preventDefault();
      depth = 0;
      setDragging(false);
      const files = Array.from(event.dataTransfer?.files ?? []);
      const { open: openFile, blocked: why, fail: tell } = latest.current;
      const reason = why() ?? (files.length > 1 ? FILE_COPY.dropOne : null);
      if (reason) tell(reason);
      else if (files[0] && !opensFile(files[0].name)) tell(FILE_COPY.dropWrong(files[0].name));
      else if (files[0]) openFile(files[0]);
    };
    const events: [string, (event: DragEvent) => void][] = [['dragenter', enter], ['dragleave', leave], ['dragover', over], ['drop', drop]];
    events.forEach(([name, handler]) => window.addEventListener(name, handler as EventListener));
    return () => events.forEach(([name, handler]) => window.removeEventListener(name, handler as EventListener));
  }, []);
  return dragging;
}
