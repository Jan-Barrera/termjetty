import type { TabModel } from '../../hooks/useSessions';
import type { HostDTO } from '../../services/bridge';

type Props = {
  tab?: TabModel;
  host?: HostDTO;
  appVersion: string;
};

export function StatusBar({ tab, host, appVersion }: Props) {
  const session = !tab || tab.draft ? (
    'No active session'
  ) : (
    <>
      {tab.session.state} · {tab.session.hostName}
      {host ? ` · ${host.address}:${host.port}` : ''} · {tab.session.cols}x{tab.session.rows}
    </>
  );

  return (
    <footer className="statusbar">
      <span className="statusbar-main">Status: {session}</span>
      <span className="statusbar-version">v{appVersion}</span>
    </footer>
  );
}