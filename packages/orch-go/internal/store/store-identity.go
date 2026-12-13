package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"fmt"
	"time"
)

// StoreID returns this store's identity, minted on first ask.
func (s *Store) StoreID(ctx context.Context) (string, error) {
	s.identityMu.Lock()
	defer s.identityMu.Unlock()
	if s.identity != "" {
		return s.identity, nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer rollback(tx)
	var id string
	err = tx.QueryRowContext(ctx, "SELECT id FROM store_identity").Scan(&id)
	if err != nil && err != sql.ErrNoRows {
		return "", err
	}
	if err == sql.ErrNoRows {
		bytes := make([]byte, 16)
		if _, err := rand.Read(bytes); err != nil {
			return "", err
		}
		bytes[6] = (bytes[6] & 0x0f) | 0x40
		bytes[8] = (bytes[8] & 0x3f) | 0x80
		id = fmt.Sprintf("%x-%x-%x-%x-%x", bytes[0:4], bytes[4:6], bytes[6:8], bytes[8:10], bytes[10:16])
		if _, err := tx.ExecContext(ctx, "INSERT INTO store_identity (id, created_at) VALUES (?, ?)", id, time.Now().UnixMilli()); err != nil {
			return "", err
		}
	}
	if err := tx.Commit(); err != nil {
		return "", err
	}
	s.identity = id
	return id, nil
}
