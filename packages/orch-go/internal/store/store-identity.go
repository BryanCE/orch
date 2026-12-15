package store

import (
	"context"
	"crypto/rand"
	"fmt"
	"time"
)

// StoreID returns this store's identity, minted on first ask.
func (s *Store) StoreID(ctx context.Context, now time.Time) (string, error) {
	s.identityMu.Lock()
	defer s.identityMu.Unlock()
	if s.identity != "" {
		return s.identity, nil
	}
	var id string
	err := s.Atomically(ctx, func(ctx context.Context) error {
		found, err := false, error(nil)
		id, found, err = queryRow(ctx, s.db, stmt("SELECT id FROM store_identity"), scanValue[string])
		if err != nil || found {
			return err
		}
		bytes := make([]byte, 16)
		if _, err := rand.Read(bytes); err != nil {
			return err
		}
		bytes[6] = (bytes[6] & 0x0f) | 0x40
		bytes[8] = (bytes[8] & 0x3f) | 0x80
		id = fmt.Sprintf("%x-%x-%x-%x-%x", bytes[0:4], bytes[4:6], bytes[6:8], bytes[8:10], bytes[10:16])
		_, err = s.db.Exec(ctx, stmt("INSERT INTO store_identity (id, created_at) VALUES (?, ?)", id, now.UnixMilli()))
		return err
	})
	if err != nil {
		return "", err
	}
	s.identity = id
	return id, nil
}
