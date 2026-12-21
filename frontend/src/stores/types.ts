import type { HostDTO, SessionDTO } from '../services/bridge';

export type Tab = {
  id: string;
  session: SessionDTO;
};

export type HostKeyPrompt = {
  challengeId: string;
  hostname: string;
  fingerprint: string;
  changed: boolean;
};

export type CredentialPrompt = {
  challengeId: string;
  message: string;
  canSave: boolean;
};

export type AppState = {
  hosts: HostDTO[];
  search: string;
  tabs: Tab[];
  activeTabId: string | null;
  hostKey?: HostKeyPrompt;
  credential?: CredentialPrompt;
};