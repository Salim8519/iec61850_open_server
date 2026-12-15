import { useCallback, useEffect, useState } from 'react';
import { terminalApi, type SavedList } from '../../../api/terminal';

/** The open project's saved sessions; read again whenever the project changes (an edit, Undo,
 *  another project opened). */
export function useSavedSessions(projectId: string, revision: number) {
  const [list, setList] = useState<SavedList | null>(null);
  const [error, setError] = useState('');
  const reload = useCallback(() => terminalApi.saved().then(answer => { setList(answer); setError(''); },
    (reason: Error) => setError(reason.message)), []);
  useEffect(() => { void reload(); }, [reload, projectId, revision]);
  return { list, error, reload };
}
