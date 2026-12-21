import type { HostDTO } from '../../services/bridge';

type Props = {
  open: boolean;
  hosts: HostDTO[];
  onClose: () => void;
  onSelect: (host: HostDTO) => void;
};

export function HostPicker({ open, hosts, onClose, onSelect }: Props) {
  if (!open) return null;

  return (
    <div className="modal-backdrop" onClick={onClose}>
      <div className="modal host-picker" onClick={(e) => e.stopPropagation()}>
        <h2>New tab — choose host</h2>
        {hosts.length === 0 ? (
          <p>No saved hosts. Add a host first.</p>
        ) : (
          <ul className="host-picker-list">
            {hosts.map((h) => (
              <li key={h.id}>
                <button
                  type="button"
                  className="host-picker-item"
                  onClick={() => {
                    onSelect(h);
                    onClose();
                  }}
                >
                  <span className="host-name">{h.name}</span>
                  <span className="host-sub">
                    {h.username ? `${h.username}@` : ''}
                    {h.address}:{h.port}
                  </span>
                </button>
              </li>
            ))}
          </ul>
        )}
        <div className="modal-actions">
          <button type="button" onClick={onClose}>
            Cancel
          </button>
        </div>
      </div>
    </div>
  );
}