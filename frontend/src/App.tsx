import { type ReactNode, useCallback, useEffect, useState } from 'react';
import { HostEditor } from './components/HostEditor/HostEditor';
import { HostSidebar } from './components/HostSidebar/HostSidebar';
import { StatusBar } from './components/StatusBar/StatusBar';
import { TabBar } from './components/TabBar/TabBar';
import { HostPicker } from './components/HostPicker/HostPicker';
import { TerminalPane } from './components/TerminalPane/TerminalPane';
import { useHosts } from './hooks/useHosts';
import { useSessions } from './hooks/useSessions';
import { bridge, type HostDTO, type HostInput } from './services/bridge';
import './App.css';

type HostKeyPrompt = {
  challengeId: string;
  hostname: string;
  fingerprint: string;
  changed: boolean;
};

type CredentialPrompt = {
  challengeId: string;
  message: string;
  canSave: boolean;
};

export default function App() {
  const { hosts, search, setSearch, create, update, remove } = useHosts();
  const {
    tabs,
    activeTabId,
    setActiveTabId,
    connect,
    connectLocal,
    closeTab,
    patchSession,
    addDraftTab,
  } = useSessions();
  const [editorOpen, setEditorOpen] = useState(false);
  const [editing, setEditing] = useState<HostDTO | undefined>();
  const [hostKey, setHostKey] = useState<HostKeyPrompt | undefined>();
  const [credential, setCredential] = useState<CredentialPrompt | undefined>();
  const [credSecret, setCredSecret] = useState('');
  const [credSave, setCredSave] = useState(true);
  const [hostPickerOpen, setHostPickerOpen] = useState(false);
  const [deleteHost, setDeleteHost] = useState<HostDTO | undefined>();
  const [appVersion, setAppVersion] = useState('0.0.1');

  const activeTab = tabs.find((t) => t.id === activeTabId);
  const activeHost = activeTab ? hosts.find((h) => h.id === activeTab.session.hostId) : undefined;

  const draftTabId = activeTab?.draft ? activeTab.id : null;

  const openConnect = useCallback(
    async (host: HostDTO, size?: { cols: number; rows: number }) => {
      const cols = size?.cols ?? activeTab?.session.cols ?? 120;
      const rows = size?.rows ?? activeTab?.session.rows ?? 35;
      await connect(host.id, cols, rows, draftTabId);
    },
    [connect, activeTab, draftTabId],
  );

  const openNewTab = useCallback(() => {
    addDraftTab();
  }, [addDraftTab]);

  const openHostPicker = useCallback(() => {
    setHostPickerOpen(true);
  }, []);

  const openLocalTerminal = useCallback(async () => {
    const cols = activeTab?.session.cols ?? 120;
    const rows = activeTab?.session.rows ?? 35;
    await connectLocal(cols, rows, draftTabId);
  }, [connectLocal, activeTab, draftTabId]);

  const onResize = useCallback((sessionId: string, cols: number, rows: number) => {
    void bridge.resizeSession(sessionId, cols, rows);
    patchSession(sessionId, { cols, rows });
  }, [patchSession]);

  useEffect(() => {
    void bridge.appVersion().then(setAppVersion).catch(() => {});
  }, []);

  useEffect(() => {
    const offs = [
      bridge.on('session:state', (e: { sessionId: string; state: string; message?: string }) => {
        patchSession(e.sessionId, { state: e.state, error: e.message });
      }),
      bridge.on('session:error', (e: { sessionId: string; message: string }) => {
        patchSession(e.sessionId, { state: 'failed', error: e.message });
      }),
      bridge.on('session:hostkey', (c: HostKeyPrompt) => setHostKey(c)),
      bridge.on('session:credential', (c: CredentialPrompt) => {
        setCredential(c);
        setCredSecret('');
      }),
    ];
    return () => {
      offs.forEach((off) => {
        if (typeof off === 'function') off();
      });
    };
  }, [patchSession]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.metaKey && e.key === 'n') {
        e.preventDefault();
        setEditing(undefined);
        setEditorOpen(true);
      }
      if (e.metaKey && e.key === 't') {
        e.preventDefault();
        openNewTab();
      }
      if (e.metaKey && e.key === 'w' && activeTabId) {
        e.preventDefault();
        void closeTab(activeTabId);
      }
      if (e.metaKey && e.key === 'f') {
        e.preventDefault();
        document.querySelector<HTMLInputElement>('.search-input')?.focus();
      }
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [activeTabId, closeTab, openNewTab]);

  const saveHost = async (input: HostInput, id?: string) => {
    if (id) await update(id, input);
    else await create(input);
  };

  const toggleFavorite = async (host: HostDTO) => {
    await update(host.id, {
      name: host.name,
      address: host.address,
      port: host.port,
      username: host.username,
      authMethod: host.authMethod,
      privateKeyPath: host.privateKeyPath,
      favorite: !host.favorite,
      tags: host.tags ?? [],
    });
  };

  return (
    <div className="app">
      <header className="toolbar">
        <span className="brand">
          Term Jetty
        </span>
      </header>
      <div className="workspace">
        <HostSidebar
          hosts={hosts}
          search={search}
          onSearch={setSearch}
          onSelect={(h) => void openConnect(h)}
          onAdd={() => {
            setEditing(undefined);
            setEditorOpen(true);
          }}
          onEdit={(h) => {
            setEditing(h);
            setEditorOpen(true);
          }}
          onDelete={(h) => {
            setDeleteHost(h);
          }}
          onToggleFavorite={(h) => void toggleFavorite(h)}
        />
        <main className="main-pane">
          <TabBar
            tabs={tabs}
            activeTabId={activeTabId}
            onSelect={setActiveTabId}
            onClose={(id) => void closeTab(id)}
            onNewTab={openNewTab}
          />
          <div className="terminal-stack">
            {tabs.map((t) =>
              t.draft ? (
                <div
                  key={t.id}
                  className={`terminal-pane ${t.id === activeTabId ? '' : 'hidden'}`}
                >
                  <EmptyState
                    onAdd={() => {
                      setEditing(undefined);
                      setEditorOpen(true);
                    }}
                    onConnect={openHostPicker}
                    onNewTerminal={() => void openLocalTerminal()}
                  />
                </div>
              ) : (
                <TerminalPane
                  key={t.id}
                  tab={t}
                  active={t.id === activeTabId}
                  onSize={onResize}
                  onRetry={() => {
                    const { hostId, cols, rows } = t.session;
                    void closeTab(t.id).then(() =>
                      hostId
                        ? connect(hostId, cols, rows)
                        : connectLocal(cols, rows),
                    );
                  }}
                />
              ),
            )}
          </div>
          <StatusBar tab={activeTab} host={activeHost} appVersion={appVersion} />
        </main>
      </div>

      <HostPicker
        open={hostPickerOpen}
        hosts={hosts}
        onClose={() => setHostPickerOpen(false)}
        onSelect={(h) => void openConnect(h)}
      />

      <HostEditor
        open={editorOpen}
        host={editing}
        onClose={() => setEditorOpen(false)}
        onSave={saveHost}
      />

      {hostKey && (
        <Modal title="Verify host key">
          <p>
            {hostKey.changed
              ? 'WARNING: The server host key has changed.'
              : 'Unknown host key for ' + hostKey.hostname}
          </p>
          <code>{hostKey.fingerprint}</code>
          <ModalActions>
            <button type="button" onClick={() => { void bridge.respondHostKey(hostKey.challengeId, 'cancel'); setHostKey(undefined); }}>
              Cancel
            </button>
            <button type="button" onClick={() => { void bridge.respondHostKey(hostKey.challengeId, 'trust_once'); setHostKey(undefined); }}>
              Trust once
            </button>
            <button className="btn primary" type="button" onClick={() => { void bridge.respondHostKey(hostKey.challengeId, 'trust_save'); setHostKey(undefined); }}>
              Trust and save
            </button>
          </ModalActions>
        </Modal>
      )}

      {deleteHost && (
        <Modal title="Delete host">
          <p>
            Delete host &ldquo;{deleteHost.name}&rdquo;?
          </p>
          <ModalActions>
            <button type="button" onClick={() => setDeleteHost(undefined)}>
              Cancel
            </button>
            <button
              className="btn primary"
              type="button"
              onClick={() => {
                void remove(deleteHost.id, true);
                setDeleteHost(undefined);
              }}
            >
              Delete
            </button>
          </ModalActions>
        </Modal>
      )}

      {credential && (
        <Modal title="Credential required">
          <p>{credential.message}</p>
          <input type="password" value={credSecret} onChange={(e) => setCredSecret(e.target.value)} autoFocus />
          {credential.canSave && (
            <label className="checkbox">
              <input type="checkbox" checked={credSave} onChange={(e) => setCredSave(e.target.checked)} />
              Save in Keychain
            </label>
          )}
          <ModalActions>
            <button type="button" onClick={() => setCredential(undefined)}>Cancel</button>
            <button
              className="btn primary"
              type="button"
              onClick={() => {
                void bridge.provideCredential(credential.challengeId, credSecret, credSave);
                setCredential(undefined);
                setCredSecret('');
              }}
            >
              Continue
            </button>
          </ModalActions>
        </Modal>
      )}
    </div>
  );
}

function EmptyState({
  onAdd,
  onConnect,
  onNewTerminal,
}: {
  onAdd: () => void;
  onConnect: () => void;
  onNewTerminal: () => void;
}) {
  return (
    <div className="empty-state">
      <button className="empty-state-btn" type="button" onClick={onAdd}>
        <IconAddHost />
        Add Host
      </button>
      <button className="empty-state-btn" type="button" onClick={onConnect}>
        <IconConnectHost />
        Connect to Host
      </button>
      <button className="empty-state-btn" type="button" onClick={onNewTerminal}>
        <IconTerminal />
        New Terminal
      </button>
    </div>
  );
}

function IconAddHost() {
  return (
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.75" aria-hidden>
      <rect x="2" y="3" width="20" height="14" rx="2" />
      <path d="M8 21h8" />
      <path d="M12 17v4" />
      <path d="M12 8v4" />
      <path d="M10 10h4" />
    </svg>
  );
}

function IconConnectHost() {
  return (
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.75" aria-hidden>
      <path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71" />
      <path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71" />
    </svg>
  );
}

function IconTerminal() {
  return (
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.75" aria-hidden>
      <rect x="3" y="4" width="18" height="16" rx="2" />
      <path d="m7 9 3 3-3 3" />
      <path d="M12 15h5" />
    </svg>
  );
}

function Modal({ title, children }: { title: string; children: ReactNode }) {
  return (
    <div className="modal-backdrop">
      <div className="modal">
        <h3>{title}</h3>
        {children}
      </div>
    </div>
  );
}

function ModalActions({ children }: { children: ReactNode }) {
  return <div className="modal-actions">{children}</div>;
}