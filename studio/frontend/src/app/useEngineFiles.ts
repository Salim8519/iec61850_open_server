import { useEffect } from 'react';
import { loadFilePlaces } from '../api/files';
import { FILE_PROBLEM_EVENT } from '../ui/chooseFile';

/** The engine's Windows file windows (ADR-0156): ask once whether it offers them, and show what
 *  went wrong with one in the app's error banner. */
export function useEngineFiles(fail: (message: string) => void): void {
  useEffect(() => {
    void loadFilePlaces();
    const show = (event: Event) => fail(String((event as CustomEvent<string>).detail));
    window.addEventListener(FILE_PROBLEM_EVENT, show);
    return () => window.removeEventListener(FILE_PROBLEM_EVENT, show);
  }, [fail]);
}
