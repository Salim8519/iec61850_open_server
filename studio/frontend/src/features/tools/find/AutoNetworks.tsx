import type { ScanNetwork } from '../../../api/find';
import type { ScanGroup } from '../../../api/tools';
import { agoText, FIND_MODE_COPY as COPY } from '../../../copy/find';
import { PanelPopover } from '../../../ui/PanelPopover';

/** What a checked network's line says: waiting, checking now, or checked when and what was found. */
function progress(group: ScanGroup | undefined, scanning: boolean): string {
  if (!group) return scanning ? COPY.waiting : COPY.notChecked;
  if (group.checked_at === null) return scanning ? COPY.checking(group.probed, group.total) : COPY.notChecked;
  return COPY.checked(agoText(group.checked_at), group.found);
}

/** The Automatic plan (ADR-0152) as one toolbar button, "Networks: 2 · 4,347 addresses". It opens a
 *  narrow list: one line per card, and under a card that is checked one line per network. Unplugged
 *  cards say so; virtual and VPN cards have an Include switch. The engine decides; this only shows. */
export function AutoNetworks({ networks, groups, scanning, include }: {
  networks: ScanNetwork[]; groups: ScanGroup[]; scanning: boolean; include: (card: string, on: boolean) => void;
}) {
  const checked = networks.filter(network => network.state === 'scan');
  const byKey = new Map(groups.map(group => [group.key, group]));
  const cards = [...new Map(networks.map(network => [network.card, network])).values()];
  const trigger = <span>{COPY.networksButton(checked.length, checked.reduce((sum, network) => sum + network.count, 0))}</span>;
  return <PanelPopover trigger={trigger} label={COPY.networksTitle}>
    <div className="find-nets">
      <p className="find-nets-note small muted">{COPY.networksNote}</p>
      {cards.map(card => {
        const own = networks.filter(network => network.card === card.card);
        const down = own.every(network => network.state === 'down');
        const on = own.filter(network => network.state === 'scan');
        return <div key={card.card} className={`find-nets-card${down ? ' down' : ''}`}>
          <div className="find-nets-head" title={own.map(network => network.own).filter(Boolean).join(', ')}>
            <strong>{card.card_name}</strong>
            {down ? <span className="find-nets-state">{COPY.notConnected}</span>
              : card.optional && <label className="find-include" title={COPY.includeHint(card.card_name)}>
                <input type="checkbox" checked={on.length > 0}
                  onChange={event => include(card.card, event.target.checked)} />{COPY.include}</label>}
          </div>
          {on.map(network => <div key={network.key} className="find-nets-line" title={network.note || undefined}>
            <span className="mono">{network.range}</span>
            <span className="find-nets-state">{progress(byKey.get(network.key), scanning)}</span>
          </div>)}
        </div>;
      })}
    </div>
  </PanelPopover>;
}
