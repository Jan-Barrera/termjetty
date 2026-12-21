import { Events } from '@wailsio/runtime';
import * as Service from '../../bindings/github.com/Jan-Barrera/termjetty/internal/app/service';
import type { HostDTO, HostInput } from '../../bindings/github.com/Jan-Barrera/termjetty/internal/hosts/models';
import type { SessionDTO } from '../../bindings/github.com/Jan-Barrera/termjetty/internal/sessions/models';

export { AuthMethod } from '../../bindings/github.com/Jan-Barrera/termjetty/internal/hosts/models';
export type { HostDTO, HostInput, SessionDTO };

type WailsEvent<T> = { data: T };

function eventData<T>(handler: (payload: T) => void) {
  return (event: WailsEvent<T>) => handler(event.data);
}

export const bridge = {
  appVersion: () => Service.AppVersion(),
  listHosts: (query: string) => Service.ListHosts(query),
  createHost: (input: HostInput) => Service.CreateHost(input),
  updateHost: (id: string, input: HostInput) => Service.UpdateHost(id, input),
  deleteHost: (id: string, deleteCredential: boolean) => Service.DeleteHost(id, deleteCredential),
  connectHost: (hostId: string, cols: number, rows: number) =>
    Service.ConnectHost(hostId, cols, rows),
  connectLocal: (cols: number, rows: number) => Service.ConnectLocal(cols, rows),
  sendInput: (sessionId: string, encoded: string) => Service.SendInput(sessionId, encoded),
  resizeSession: (sessionId: string, cols: number, rows: number) =>
    Service.ResizeSession(sessionId, cols, rows),
  closeSession: (sessionId: string) => Service.CloseSession(sessionId),
  listSessions: () => Service.ListSessions(),
  respondHostKey: (challengeId: string, decision: string) =>
    Service.RespondToHostKeyChallenge(challengeId, decision),
  provideCredential: (challengeId: string, secret: string, save: boolean) =>
    Service.ProvideCredential(challengeId, secret, save),
  on: <T>(eventName: string, handler: (payload: T) => void) =>
    Events.On(eventName, eventData(handler)),
};