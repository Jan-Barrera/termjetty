import { FitAddon } from '@xterm/addon-fit';
import { Terminal } from '@xterm/xterm';
import { useEffect, useRef, useCallback } from 'react';
import '@xterm/xterm/css/xterm.css';
import { bridge } from '../../services/bridge';
import type { TabModel } from '../../hooks/useSessions';

function toBase64(bytes: Uint8Array): string {
  let binary = '';
  bytes.forEach((b) => { binary += String.fromCharCode(b); });
  return btoa(binary);
}

function fromBase64(encoded: string): Uint8Array {
  const raw = atob(encoded);
  return Uint8Array.from(raw, (c) => c.charCodeAt(0));
}

type Props = {
  tab: TabModel;
  active: boolean;
  onRetry: () => void;
  onSize: (sessionId: string, cols: number, rows: number) => void;
};

function writeDecoded(term: Terminal, encoded: string) {
  const bytes = fromBase64(encoded);
  term.write(bytes);
}

export function TerminalPane({ tab, active, onRetry, onSize }: Props) {
  const containerRef = useRef<HTMLDivElement>(null);
  const termRef = useRef<Terminal | null>(null);
  const fitRef = useRef<FitAddon | null>(null);
  const pendingOutputRef = useRef<string[]>([]);
  const onSizeRef = useRef(onSize);
  onSizeRef.current = onSize;

  const applyOutput = useCallback((encoded: string) => {
    const term = termRef.current;
    if (!term) {
      pendingOutputRef.current.push(encoded);
      return;
    }
    writeDecoded(term, encoded);
  }, []);

  const fitAndNotify = useCallback(() => {
    const term = termRef.current;
    const fit = fitRef.current;
    if (!term || !fit) return;
    fit.fit();
    onSizeRef.current(tab.id, term.cols, term.rows);
  }, [tab.id]);

  useEffect(() => {
    const el = containerRef.current;
    if (!el) return;

    const term = new Terminal({
      cursorBlink: true,
      fontSize: 13,
      lineHeight: 1.15,
      fontFamily: 'SF Mono, Menlo, Monaco, "Courier New", monospace',
      scrollback: 10000,
      allowTransparency: false,
      theme: {
        background: '#000000',
        foreground: '#e5e5e5',
        cursor: '#e5e5e5',
        cursorAccent: '#000000',
        selectionBackground: '#3a3a3a',
        selectionForeground: '#ffffff',
        black: '#000000',
        red: '#ff5f57',
        green: '#28c840',
        yellow: '#febc2e',
        blue: '#4080ff',
        magenta: '#bc4cff',
        cyan: '#58c2ff',
        white: '#e5e5e5',
        brightBlack: '#6e6e6e',
        brightRed: '#ff7b72',
        brightGreen: '#3ddc84',
        brightYellow: '#ffd60a',
        brightBlue: '#6ca8ff',
        brightMagenta: '#d9a6ff',
        brightCyan: '#8ce7ff',
        brightWhite: '#ffffff',
      },
    });
    const fit = new FitAddon();
    term.loadAddon(fit);
    term.open(el);
    fit.fit();
    onSizeRef.current(tab.id, term.cols, term.rows);
    termRef.current = term;
    fitRef.current = fit;

    for (const encoded of pendingOutputRef.current) {
      writeDecoded(term, encoded);
    }
    pendingOutputRef.current = [];

    const disposeData = term.onData((data) => {
      void bridge.sendInput(tab.id, toBase64(new TextEncoder().encode(data)));
    });

    let debounce: number | undefined;
    const ro = new ResizeObserver(() => {
      window.clearTimeout(debounce);
      debounce = window.setTimeout(() => fitAndNotify(), 80);
    });
    ro.observe(el);

    return () => {
      window.clearTimeout(debounce);
      ro.disconnect();
      disposeData.dispose();
      term.dispose();
      termRef.current = null;
      fitRef.current = null;
      pendingOutputRef.current = [];
    };
  }, [tab.id, fitAndNotify]);

  useEffect(() => {
    if (active) {
      fitAndNotify();
      termRef.current?.focus();
    }
  }, [active, fitAndNotify]);

  useEffect(() => {
    const off = bridge.on('session:output', (payload: { sessionId: string; data: string }) => {
      if (payload.sessionId !== tab.id) return;
      applyOutput(payload.data);
    });
    return () => {
      if (typeof off === 'function') off();
    };
  }, [tab.id, applyOutput]);

  const failed = tab.session.state === 'failed';
  const connecting =
    tab.session.state === 'connecting' ||
    tab.session.state === 'authenticating' ||
    tab.session.state === 'verifying_host_key' ||
    tab.session.state === 'opening_pty';

  return (
    <div className={`terminal-pane ${active ? 'visible' : 'hidden'}`}>
      <div ref={containerRef} className="terminal-host" />
      {connecting && <div className="overlay">Connecting…</div>}
      {failed && (
        <div className="overlay error">
          <p>{tab.session.error ?? 'Connection failed'}</p>
          <button className="btn primary" type="button" onClick={onRetry}>
            Retry
          </button>
        </div>
      )}
    </div>
  );
}