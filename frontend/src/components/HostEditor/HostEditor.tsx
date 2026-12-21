import { type FormEvent, useEffect, useState } from 'react';
import { AuthMethod, type HostDTO, type HostInput } from '../../services/bridge';

type Props = {
  open: boolean;
  host?: HostDTO;
  onClose: () => void;
  onSave: (input: HostInput, id?: string) => Promise<void>;
};

const empty: HostInput = {
  name: '',
  address: '',
  port: 22,
  username: '',
  authMethod: AuthMethod.AuthAgent,
  favorite: false,
  tags: [],
};

export function HostEditor({ open, host, onClose, onSave }: Props) {
  const [form, setForm] = useState<HostInput>(empty);
  const [secret, setSecret] = useState('');
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    if (host) {
      setForm({
        name: host.name,
        address: host.address,
        port: host.port,
        username: host.username,
        authMethod: host.authMethod,
        privateKeyPath: host.privateKeyPath,
        favorite: host.favorite,
        tags: host.tags ?? [],
      });
    } else {
      setForm(empty);
    }
    setSecret('');
  }, [host, open]);

  if (!open) return null;

  const submit = async (e: FormEvent) => {
    e.preventDefault();
    setSaving(true);
    try {
      const input: HostInput = { ...form };
      if (secret) input.secret = secret;
      await onSave(input, host?.id);
      onClose();
    } finally {
      setSaving(false);
    }
  };

  return (
    <div className="modal-backdrop" onClick={onClose}>
      <form className="modal" onClick={(e) => e.stopPropagation()} onSubmit={submit}>
        <h2>{host ? 'Edit host' : 'Add host'}</h2>
        <label>
          Name
          <input
            value={form.name}
            placeholder="Optional — defaults to hostname"
            onChange={(e) => setForm({ ...form, name: e.target.value })}
          />
        </label>
        <label>
          Address
          <input
            value={form.address}
            placeholder="e.g. 127.0.0.1"
            onChange={(e) => setForm({ ...form, address: e.target.value })}
            required
          />
        </label>
        <label>
          Port
          <input
            type="number"
            value={form.port}
            onChange={(e) => setForm({ ...form, port: Number(e.target.value) })}
          />
        </label>
        <label>
          Username
          <input
            value={form.username}
            placeholder="Optional — defaults to your user"
            onChange={(e) => setForm({ ...form, username: e.target.value })}
          />
        </label>
        <label>
          Auth method
          <select
            value={form.authMethod}
            onChange={(e) => setForm({ ...form, authMethod: e.target.value as AuthMethod })}
          >
            <option value="agent">SSH agent / default keys (like Terminal ssh)</option>
            <option value="password">Password</option>
            <option value="private_key">Private key file</option>
          </select>
        </label>
        {form.authMethod === AuthMethod.AuthPrivateKey && (
          <label>
            Private key path
            <input
              value={form.privateKeyPath ?? ''}
              onChange={(e) => setForm({ ...form, privateKeyPath: e.target.value })}
            />
          </label>
        )}
        {form.authMethod === AuthMethod.AuthPassword && (
          <label>
            Password {host?.hasCredential ? '(saved in Keychain)' : ''}
            <input
              type="password"
              value={secret}
              placeholder={host?.hasCredential ? 'Leave blank to keep' : ''}
              onChange={(e) => setSecret(e.target.value)}
            />
          </label>
        )}
        <div className="modal-actions">
          <button type="button" onClick={onClose}>
            Cancel
          </button>
          <button className="btn primary" type="submit" disabled={saving}>
            Save
          </button>
        </div>
      </form>
    </div>
  );
}