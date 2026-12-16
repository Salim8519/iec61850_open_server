import { useEffect, useState } from 'react';
import { api } from '../../../api/client';
import type { Adapter } from '../../../api/network';
import { cardChoices } from '../../../copy/terminal';

/** The "Connect from" choices: Automatic, then this PC's cards and addresses once read. When the
 *  list cannot be read, Automatic and Custom… stay. */
export function useCards(wanted: boolean): [string, string][] {
  const [cards, setCards] = useState<[string, string][]>(() => cardChoices([]));
  useEffect(() => {
    if (!wanted) return;
    let live = true;
    api<{ adapters: Adapter[] }>('/network/adapters').then(
      answer => { if (live) setCards(cardChoices(answer.adapters ?? [])); }, () => undefined);
    return () => { live = false; };
  }, [wanted]);
  return cards;
}
