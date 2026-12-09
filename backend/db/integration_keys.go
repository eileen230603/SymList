package db

import "context"

type IntegrationKey struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Scope     string `json:"scope"`
	Prefix    string `json:"prefix"`
	CreatedAt string `json:"createdAt"`
}

func (s *Store) ListIntegrationKeys(ctx context.Context) ([]IntegrationKey, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT id, name, scope, prefix, created_at FROM integration_keys ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	keys := []IntegrationKey{}
	for rows.Next() {
		var key IntegrationKey
		if err := rows.Scan(&key.ID, &key.Name, &key.Scope, &key.Prefix, &key.CreatedAt); err != nil {
			return nil, err
		}
		keys = append(keys, key)
	}
	return keys, rows.Err()
}

func (s *Store) CreateIntegrationKey(ctx context.Context, key *IntegrationKey, digest []byte) error {
	return s.DB.QueryRowContext(ctx, `INSERT INTO integration_keys(name, scope, prefix, digest, created_at)
VALUES (?, ?, ?, ?, ?) RETURNING id`, key.Name, key.Scope, key.Prefix, digest, key.CreatedAt).Scan(&key.ID)
}

func (s *Store) DeleteIntegrationKey(ctx context.Context, id int64) (bool, error) {
	result, err := s.DB.ExecContext(ctx, `DELETE FROM integration_keys WHERE id = ?`, id)
	if err != nil {
		return false, err
	}
	count, err := result.RowsAffected()
	return count > 0, err
}

func (s *Store) CheckIntegrationKey(ctx context.Context, scope string, digest []byte) (configured, matches bool, err error) {
	err = s.DB.QueryRowContext(ctx, `SELECT
EXISTS(SELECT 1 FROM integration_keys WHERE scope = ?),
EXISTS(SELECT 1 FROM integration_keys WHERE digest = ? AND scope = ?)`, scope, digest, scope).Scan(&configured, &matches)
	return
}
