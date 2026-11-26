import { useEffect, useState } from 'react';
import { findApi, type RangePlan, type ScanCard } from '../../../api/find';
import { FIND_MODE_COPY as COPY } from '../../../copy/find';
import { CardOptions } from './CardOptions';

/** Specific range (ADR-0152): the addresses to check and the card they go out from. The Go engine
 *  reads the text and answers how many addresses and which card address; nothing is probed until
 *  Find IEDs is pressed. */
export function RangeForm({ cards, saved, savedCard, port, scanning, setReady }: {
  cards: ScanCard[]; saved: string; savedCard: string; port: string; scanning: boolean;
  setReady: (ready: { range: string; card: string } | null) => void;
}) {
  const [text, setText] = useState(saved);
  const [card, setCard] = useState(savedCard);
  const [plan, setPlan] = useState<RangePlan | null>(null);
  const [error, setError] = useState('');
  useEffect(() => {
    if (!text.trim()) { setPlan(null); setError(''); setReady(null); return undefined; }
    const timer = setTimeout(() => findApi.plan(text, Number(port) || 102, card)
      .then(value => { setPlan(value); setError(''); setReady({ range: text, card }); })
      .catch(reason => { setPlan(null); setError(reason.message); setReady(null); }), 250);
    return () => clearTimeout(timer);
  }, [text, card, port, setReady]);
  return <div className="find-range">
    <label className="find-range-text">{COPY.rangeLabel}
      <input value={text} onChange={event => setText(event.target.value)} disabled={scanning} spellCheck={false}
        placeholder={COPY.rangePlaceholder} /></label>
    <label>{COPY.cardLabel}<select value={card} onChange={event => setCard(event.target.value)} disabled={scanning}>
      <CardOptions cards={cards} /></select></label>
    {plan && <span className="find-preview">{COPY.willCheck(plan.count, plan.card_name, plan.local)}</span>}
    {error && <p className="explorer-error find-error" role="alert">{error}</p>}
  </div>;
}
