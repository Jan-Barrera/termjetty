import type { TabModel } from '../../hooks/useSessions';

type Props = {
  tabs: TabModel[];
  activeTabId: string | null;
  onSelect: (id: string) => void;
  onClose: (id: string) => void;
  onNewTab: () => void;
};

export function TabBar({ tabs, activeTabId, onSelect, onClose, onNewTab }: Props) {
  return (
    <div className="tabbar">
      {tabs.map((t) => (
        <div key={t.id} className={`tab ${t.id === activeTabId ? 'active' : ''}`}>
          <button type="button" className="tab-label" onClick={() => onSelect(t.id)}>
            {!t.draft && <span className={`dot state-${t.session.state}`} />}
            <span className="tab-title">{t.session.hostName}</span>
          </button>
          <button
            type="button"
            className="tab-close"
            title="Close tab"
            aria-label={`Close ${t.session.hostName}`}
            onClick={() => onClose(t.id)}
          >
            ×
          </button>
        </div>
      ))}
      <button className="tab new-tab" onClick={onNewTab} title="New tab">
        +
      </button>
    </div>
  );
}