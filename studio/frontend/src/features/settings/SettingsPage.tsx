import { useEffect, useState } from 'react';
import { api } from '../../api/client';
import type { NpcapStatus } from '../../api/network';
import type { Project } from '../../api/types';
import { SegmentedControl } from '../../ui/SegmentedControl';
import { StatusPill } from '../../ui/StatusPill';
import { UI_STATUS } from '../../copy/status';
import { NetworkSettings } from './NetworkSettings';
import { LicenseSection } from './LicenseSection';
import { DisplaySection } from './DisplaySection';
import { DISPLAY_COPY } from '../../copy/display';
import { UpdateSection } from './UpdateSection';
import { loadFilePlaces } from '../../api/files';
import { FILE_COPY } from '../../copy/files';
import type { useUpdateStatus } from '../../api/updates';
import './settings.css';

export function SettingsPage({ project, locked, perform, openTraffic, update }: {
  project: Project; locked: boolean; perform: (task: () => Promise<unknown>) => Promise<void>; openTraffic: () => void;
  update: ReturnType<typeof useUpdateStatus>;
}) {
  const [view, setView] = useState<'network' | 'display' | 'license' | 'about'>('network');
  const [npcap, setNpcap] = useState<NpcapStatus | null>(null);
  useEffect(() => { api<{ npcap: NpcapStatus }>('/network').then(value => setNpcap(value.npcap)).catch(() => {}); }, []);
  // The Go engine names its data folder (ADR-0157); the frozen Python engine does not.
  const [dataFolder, setDataFolder] = useState('');
  useEffect(() => { loadFilePlaces().then(places => setDataFolder(places?.data_folder ?? '')).catch(() => {}); }, []);
  const rows: [string, string][] = [
    ['Project', project.name], ['Project format', 'ScadaBench project (.scadabench)'],
    ['Session', `${project.session_id.slice(0, 8)} · revision ${project.revision}`],
    ['IEDs', String(project.ieds.length)], ['Equipment on the diagram', String(project.diagram.nodes.length)],
    ...(dataFolder ? [[FILE_COPY.dataFolder, dataFolder] as [string, string]] : []),
  ];
  return <div className="content">
    <SegmentedControl label="Settings sections" value={view} onChange={setView}
      options={[{ value: 'network', label: 'Network & GOOSE' }, { value: 'display', label: DISPLAY_COPY.section },
        { value: 'license', label: 'License' }, { value: 'about', label: 'About' }]} />
    {view === 'network' && <NetworkSettings project={project} locked={locked} perform={perform}
      openTraffic={openTraffic} />}
    {view === 'display' && <DisplaySection />}
    {view === 'license' && <LicenseSection />}
    {view === 'about' && <div className="card"><div className="card-heading"><h2>About this app</h2>
      {npcap && <StatusPill status={npcap.installed ? UI_STATUS.npcap_ready : UI_STATUS.npcap_missing} />}</div>
      <table><tbody>{rows.map(([label, value]) => <tr key={label}><td className="muted" style={{ width: 240 }}>{label}</td>
        <td><strong className={label === FILE_COPY.dataFolder ? 'settings-path mono' : undefined}>{value}</strong></td></tr>)}</tbody></table>
      <UpdateSection status={update.status} change={update.change} checkNow={update.checkNow} />
      <div className="card-body"><p className="small muted" style={{ margin: 0 }}>ScadaBench is a laboratory tool. Do not connect it
        to an operational substation network. {dataFolder ? FILE_COPY.dataFolderNote : 'Logs are saved in the data folder.'}</p></div></div>}
  </div>;
}
