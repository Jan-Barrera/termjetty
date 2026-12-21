import { useCallback, useEffect, useState } from 'react';
import { bridge, type SessionDTO } from '../services/bridge';

export const NEW_TAB_LABEL = 'New Tab';

export type TabModel = {
  id: string;
  session: SessionDTO;
  draft?: boolean;
};

let draftTabSeq = 0;

function newDraftTabId(): string {
  draftTabSeq += 1;
  const rand =
    typeof crypto !== 'undefined' && 'randomUUID' in crypto
      ? crypto.randomUUID()
      : Math.random().toString(36).slice(2);
  return `draft-${draftTabSeq}-${rand}`;
}

function createDraftTab(): TabModel {
  const id = newDraftTabId();
  return {
    id,
    draft: true,
    session: {
      sessionId: '',
      hostId: '',
      hostName: NEW_TAB_LABEL,
      state: 'draft',
      cols: 120,
      rows: 35,
    },
  };
}

export function isDraftTab(tab: TabModel | undefined): boolean {
  return tab?.draft === true;
}

const initial = (() => {
  const tab = createDraftTab();
  return { tabs: [tab] as TabModel[], activeTabId: tab.id };
})();

export function useSessions() {
  const [tabs, setTabs] = useState<TabModel[]>(initial.tabs);
  const [activeTabId, setActiveTabId] = useState<string | null>(initial.activeTabId);

  const upsertSession = useCallback((sess: SessionDTO) => {
    setTabs((prev) => {
      const idx = prev.findIndex((t) => t.id === sess.sessionId);
      if (idx >= 0) {
        const next = [...prev];
        next[idx] = { id: sess.sessionId, session: sess };
        return next;
      }
      return [...prev, { id: sess.sessionId, session: sess }];
    });
  }, []);

  const patchSession = useCallback((sessionId: string, patch: Partial<SessionDTO>) => {
    setTabs((prev) =>
      prev.map((t) =>
        t.id === sessionId ? { ...t, session: { ...t.session, ...patch } } : t,
      ),
    );
  }, []);

  const addDraftTab = useCallback(() => {
    const tab = createDraftTab();
    setTabs((prev) => [...prev, tab]);
    setActiveTabId(tab.id);
    return tab;
  }, []);

  const replaceDraftOrUpsert = useCallback((sess: SessionDTO, replaceDraftId?: string | null) => {
    setTabs((prev) => {
      if (replaceDraftId) {
        const draftIdx = prev.findIndex((t) => t.id === replaceDraftId && t.draft);
        if (draftIdx >= 0) {
          const next = [...prev];
          next[draftIdx] = { id: sess.sessionId, session: sess };
          return next;
        }
      }
      const idx = prev.findIndex((t) => t.id === sess.sessionId);
      if (idx >= 0) {
        const next = [...prev];
        next[idx] = { id: sess.sessionId, session: sess };
        return next;
      }
      return [...prev, { id: sess.sessionId, session: sess }];
    });
    setActiveTabId(sess.sessionId);
  }, []);

  const connect = async (
    hostId: string,
    cols: number,
    rows: number,
    replaceDraftId?: string | null,
  ) => {
    const sess = await bridge.connectHost(hostId, cols, rows);
    replaceDraftOrUpsert(sess, replaceDraftId);
    return sess;
  };

  const connectLocal = async (cols: number, rows: number, replaceDraftId?: string | null) => {
    const sess = await bridge.connectLocal(cols, rows);
    replaceDraftOrUpsert(sess, replaceDraftId);
    return sess;
  };

  const closeTab = async (tabId: string) => {
    let closing: TabModel | undefined;
    let nextTabs: TabModel[] = [];
    setTabs((prev) => {
      closing = prev.find((t) => t.id === tabId);
      nextTabs = prev.filter((t) => t.id !== tabId);
      if (nextTabs.length === 0) {
        nextTabs = [createDraftTab()];
      }
      return nextTabs;
    });

    setActiveTabId((cur) =>
      cur === tabId ? nextTabs[nextTabs.length - 1]?.id ?? null : cur,
    );

    if (!closing || isDraftTab(closing)) {
      return;
    }

    const sessionId = closing.session.sessionId || tabId;
    try {
      await bridge.closeSession(sessionId);
    } catch {
      const list = await bridge.listSessions();
      setTabs((prev) => {
        const drafts = prev.filter((t) => isDraftTab(t));
        const sessions = list.map((sess) => ({ id: sess.sessionId, session: sess }));
        return [...drafts, ...sessions];
      });
      setActiveTabId((cur) => {
        if (cur && nextTabs.some((t) => t.id === cur)) {
          return cur;
        }
        return nextTabs[nextTabs.length - 1]?.id ?? null;
      });
    }
  };

  useEffect(() => {
    void bridge.listSessions().then((list) => {
      if (list.length === 0) {
        return;
      }
      setTabs(list.map((sess) => ({ id: sess.sessionId, session: sess })));
      setActiveTabId(list[list.length - 1]?.sessionId ?? null);
    });
  }, []);

  return {
    tabs,
    activeTabId,
    setActiveTabId,
    connect,
    connectLocal,
    closeTab,
    patchSession,
    upsertSession,
    addDraftTab,
  };
}