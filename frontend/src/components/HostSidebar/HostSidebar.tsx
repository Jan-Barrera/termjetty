import type { HostDTO } from '../../services/bridge';

type Props = {
  hosts: HostDTO[];
  search: string;
  onSearch: (q: string) => void;
  onSelect: (host: HostDTO) => void;
  onAdd: () => void;
  onEdit: (host: HostDTO) => void;
  onDelete: (host: HostDTO) => void;
  onToggleFavorite: (host: HostDTO) => void;
};

export function HostSidebar({
  hosts,
  search,
  onSearch,
  onSelect,
  onAdd,
  onEdit,
  onDelete,
  onToggleFavorite,
}: Props) {
  const favorites = hosts.filter((h) => h.favorite);
  const rest = hosts.filter((h) => !h.favorite);

  const renderHost = (h: HostDTO) => (
    <li key={h.id} className="host-item" onClick={() => onSelect(h)} onContextMenu={(e) => e.preventDefault()}>
      <div className="host-main">
        {/*<button*/}
        {/*  className="fav-btn"*/}
        {/*  title="Favorite"*/}
        {/*  onClick={(e) => {*/}
        {/*    e.stopPropagation();*/}
        {/*    onToggleFavorite(h);*/}
        {/*  }}*/}
        {/*>*/}
        {/*  {h.favorite ? '★' : '☆'}*/}
        {/*</button>*/}
        <div>
          <div className="host-name">{h.name}</div>
          <div className="host-sub">
            {h.username ? `${h.username}@` : ''}
            {h.address}:{h.port}
          </div>
        </div>
      </div>
      <div
        className="host-item-actions"
        onClick={(e) => e.stopPropagation()}
        onKeyDown={(e) => e.stopPropagation()}
      >
        <button
          type="button"
          className="host-icon-btn"
          title="Edit host"
          aria-label="Edit host"
          onClick={() => onEdit(h)}
        >
          <IconPencil />
        </button>
        <button
          type="button"
          className="host-icon-btn host-icon-btn-danger"
          title="Delete host"
          aria-label="Delete host"
          onClick={() => onDelete(h)}
        >
          <IconTrash />
        </button>
      </div>
    </li>
  );

  return (
    <aside className="sidebar">
      <div className="sidebar-toolbar">
        <input
          className="search-input"
          placeholder="Search hosts"
          value={search}
          onChange={(e) => onSearch(e.target.value)}
        />
        <button className="btn primary" onClick={onAdd} title="Add host (⌘N)">
          +
        </button>
      </div>
      <div className="host-groups">
        {/*<section>*/}
        {/*  <h3>Favorites</h3>*/}
        {/*  <ul>{favorites.map(renderHost)}</ul>*/}
        {/*</section>*/}
        <section>
          <h3>Hosts</h3>
          <ul>
            {hosts.length === 0 && search.trim() === '' ? (
              <li className="host-list-empty">Empty</li>
            ) : (
              rest.map(renderHost)
            )}
          </ul>
        </section>
      </div>
    </aside>
  );
}

function IconPencil() {
  return (
    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" aria-hidden>
      <path d="M12 20h9" />
      <path d="M16.5 3.5a2.12 2.12 0 0 1 3 3L7 19l-4 1 1-4Z" />
    </svg>
  );
}

function IconTrash() {
  return (
    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" aria-hidden>
      <path d="M3 6h18" />
      <path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6" />
      <path d="M8 6V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2" />
    </svg>
  );
}