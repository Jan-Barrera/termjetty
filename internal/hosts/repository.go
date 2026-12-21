package hosts

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/Jan-Barrera/termjetty/internal/storage"
)

type Repository struct {
	db *storage.DB
}

func NewRepository(db *storage.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) List(ctx context.Context, query string) ([]Host, error) {
	q := strings.TrimSpace(query)
	var rows *sql.Rows
	var err error
	if q == "" {
		rows, err = r.db.Conn().QueryContext(ctx, `
			SELECT id, name, address, port, username, auth_method, private_key_path, credential_ref, favorite, created_at, updated_at
			FROM hosts ORDER BY favorite DESC, name COLLATE NOCASE ASC`)
	} else {
		like := "%" + q + "%"
		rows, err = r.db.Conn().QueryContext(ctx, `
			SELECT id, name, address, port, username, auth_method, private_key_path, credential_ref, favorite, created_at, updated_at
			FROM hosts
			WHERE name LIKE ? COLLATE NOCASE OR address LIKE ? COLLATE NOCASE OR username LIKE ? COLLATE NOCASE
			ORDER BY favorite DESC, name COLLATE NOCASE ASC`, like, like, like)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var hosts []Host
	for rows.Next() {
		h, err := scanHost(rows)
		if err != nil {
			return nil, err
		}
		hosts = append(hosts, h)
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	for i := range hosts {
		tags, err := r.tagsForHost(ctx, hosts[i].ID)
		if err != nil {
			return nil, err
		}
		hosts[i].Tags = tags
	}
	return hosts, nil
}

func (r *Repository) Get(ctx context.Context, id string) (Host, error) {
	row := r.db.Conn().QueryRowContext(ctx, `
		SELECT id, name, address, port, username, auth_method, private_key_path, credential_ref, favorite, created_at, updated_at
		FROM hosts WHERE id = ?`, id)
	h, err := scanHost(row)
	if err == sql.ErrNoRows {
		return Host{}, fmt.Errorf("HOST_NOT_FOUND")
	}
	if err != nil {
		return Host{}, err
	}
	h.Tags, err = r.tagsForHost(ctx, id)
	return h, err
}

func (r *Repository) Create(ctx context.Context, in HostInput, credentialRef *string) (Host, error) {
	if err := ValidateInput(in); err != nil {
		return Host{}, err
	}
	NormalizeInput(&in)
	now := time.Now().UTC()
	id := uuid.NewString()
	h := Host{
		ID:             id,
		Name:           strings.TrimSpace(in.Name),
		Address:        strings.TrimSpace(in.Address),
		Port:           portOrDefault(in.Port),
		Username:       strings.TrimSpace(in.Username),
		AuthMethod:     in.AuthMethod,
		PrivateKeyPath: in.PrivateKeyPath,
		CredentialRef:  credentialRef,
		Favorite:       in.Favorite,
		Tags:           in.Tags,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	err := r.db.WithTx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO hosts(id, name, address, port, username, auth_method, private_key_path, credential_ref, favorite, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			h.ID, h.Name, h.Address, h.Port, h.Username, string(h.AuthMethod),
			nullStr(h.PrivateKeyPath), nullStr(h.CredentialRef), boolInt(h.Favorite),
			formatTime(h.CreatedAt), formatTime(h.UpdatedAt),
		)
		if err != nil {
			return err
		}
		return r.setTagsTx(ctx, tx, h.ID, in.Tags)
	})
	return h, err
}

func (r *Repository) Update(ctx context.Context, id string, in HostInput, credentialRef *string, clearCredential bool) (Host, error) {
	if err := ValidateInput(in); err != nil {
		return Host{}, err
	}
	NormalizeInput(&in)
	existing, err := r.Get(ctx, id)
	if err != nil {
		return Host{}, err
	}
	now := time.Now().UTC()
	if credentialRef == nil && !clearCredential {
		credentialRef = existing.CredentialRef
	} else if clearCredential {
		credentialRef = nil
	}
	h := Host{
		ID:             id,
		Name:           strings.TrimSpace(in.Name),
		Address:        strings.TrimSpace(in.Address),
		Port:           portOrDefault(in.Port),
		Username:       strings.TrimSpace(in.Username),
		AuthMethod:     in.AuthMethod,
		PrivateKeyPath: in.PrivateKeyPath,
		CredentialRef:  credentialRef,
		Favorite:       in.Favorite,
		Tags:           in.Tags,
		CreatedAt:      existing.CreatedAt,
		UpdatedAt:      now,
	}
	err = r.db.WithTx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `
			UPDATE hosts SET name=?, address=?, port=?, username=?, auth_method=?, private_key_path=?, credential_ref=?, favorite=?, updated_at=?
			WHERE id=?`,
			h.Name, h.Address, h.Port, h.Username, string(h.AuthMethod),
			nullStr(h.PrivateKeyPath), nullStr(h.CredentialRef), boolInt(h.Favorite),
			formatTime(h.UpdatedAt), h.ID,
		)
		if err != nil {
			return err
		}
		return r.setTagsTx(ctx, tx, h.ID, in.Tags)
	})
	return h, err
}

func (r *Repository) Delete(ctx context.Context, id string) error {
	res, err := r.db.Conn().ExecContext(ctx, `DELETE FROM hosts WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("HOST_NOT_FOUND")
	}
	return nil
}

func (r *Repository) setTagsTx(ctx context.Context, tx *sql.Tx, hostID string, tags []string) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM host_tags WHERE host_id = ?`, hostID); err != nil {
		return err
	}
	for _, raw := range tags {
		name := strings.TrimSpace(raw)
		if name == "" {
			continue
		}
		tagID, err := r.ensureTagTx(ctx, tx, name)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO host_tags(host_id, tag_id) VALUES (?, ?)`, hostID, tagID); err != nil {
			return err
		}
	}
	return nil
}

func (r *Repository) ensureTagTx(ctx context.Context, tx *sql.Tx, name string) (string, error) {
	var id string
	err := tx.QueryRowContext(ctx, `SELECT id FROM tags WHERE name = ?`, name).Scan(&id)
	if err == nil {
		return id, nil
	}
	if err != sql.ErrNoRows {
		return "", err
	}
	id = uuid.NewString()
	_, err = tx.ExecContext(ctx, `INSERT INTO tags(id, name) VALUES (?, ?)`, id, name)
	return id, err
}

func (r *Repository) tagsForHost(ctx context.Context, hostID string) ([]string, error) {
	rows, err := r.db.Conn().QueryContext(ctx, `
		SELECT t.name FROM tags t
		JOIN host_tags ht ON ht.tag_id = t.id
		WHERE ht.host_id = ?
		ORDER BY t.name COLLATE NOCASE`, hostID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tags []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		tags = append(tags, name)
	}
	return tags, rows.Err()
}

type scannable interface {
	Scan(dest ...any) error
}

func scanHost(row scannable) (Host, error) {
	var h Host
	var auth string
	var pk, cred sql.NullString
	var fav int
	var created, updated string
	err := row.Scan(&h.ID, &h.Name, &h.Address, &h.Port, &h.Username, &auth, &pk, &cred, &fav, &created, &updated)
	if err != nil {
		return Host{}, err
	}
	h.AuthMethod = AuthMethod(auth)
	if pk.Valid {
		h.PrivateKeyPath = &pk.String
	}
	if cred.Valid {
		h.CredentialRef = &cred.String
	}
	h.Favorite = fav == 1
	var perr error
	h.CreatedAt, perr = time.Parse(time.RFC3339Nano, created)
	if perr != nil {
		h.CreatedAt, _ = time.Parse(time.RFC3339, created)
	}
	h.UpdatedAt, perr = time.Parse(time.RFC3339Nano, updated)
	if perr != nil {
		h.UpdatedAt, _ = time.Parse(time.RFC3339, updated)
	}
	return h, nil
}

func ToDTO(h Host) HostDTO {
	return HostDTO{
		ID:             h.ID,
		Name:           h.Name,
		Address:        h.Address,
		Port:           h.Port,
		Username:       h.Username,
		AuthMethod:     h.AuthMethod,
		PrivateKeyPath: h.PrivateKeyPath,
		HasCredential:  h.CredentialRef != nil,
		Favorite:       h.Favorite,
		Tags:           h.Tags,
	}
}

func nullStr(s *string) any {
	if s == nil {
		return nil
	}
	return *s
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func formatTime(t time.Time) string {
	return t.UTC().Format(time.RFC3339Nano)
}

func portOrDefault(p uint16) uint16 {
	if p == 0 {
		return 22
	}
	return p
}