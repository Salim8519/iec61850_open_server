import type { ScanCard } from '../../../api/find';
import { FIND_MODE_COPY as COPY } from '../../../copy/find';

/** The "Go out from" choices (ADR-0152): Windows chooses, then every card; one that is not connected
 *  or has no usable address is listed but cannot be chosen, and says why. */
export function CardOptions({ cards }: { cards: ScanCard[] }) {
  return <>
    <option value="">{COPY.cardAuto}</option>
    {cards.map(item => <option key={item.guid} value={item.guid} disabled={item.status !== 'Up' || !item.usable}>
      {item.status !== 'Up' ? COPY.cardDown(item.name) : !item.usable ? COPY.cardNoAddress(item.name) : item.name}</option>)}
  </>;
}
