package store

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// HostBinding is what binding a settings name to the host that answered on its route decided.
type HostBinding struct {
	Kind    string       `json:"kind"`
	BoundID orchd.HostId `json:"boundId,omitempty"`
}

// HostLinkRecord is one recorded stretch of time orch held a live link to a host.
type HostLinkRecord struct {
	Since    int64  `json:"since"`
	Until    *int64 `json:"until"`
	LastSeen int64  `json:"lastSeen"`
}

// HostOffline reports when a host was last seen, or null when its link is up.
type HostOffline struct {
	LastSeen *int64 `json:"lastSeen"`
}

// HostPlexerRecord is one host's installed plexer version over an interval.
type HostPlexerRecord struct {
	HostID   orchd.HostId `json:"hostId"`
	PlexerID string       `json:"plexerId"`
	Since    int64        `json:"since"`
	Until    *int64       `json:"until"`
	Version  string       `json:"version"`
}

// LinkedHost is a host orch reaches over a link: its id, and the name settings gives it.
type LinkedHost struct {
	ID   orchd.HostId `json:"id"`
	Name string       `json:"name"`
}

// BindHostName binds name to the host that answered as host. The first answer binds the name;
// a later answer from another id is a different machine and is refused.
func (s *Store) BindHostName(ctx context.Context, name string, host orchd.HostIdentity, now int64) (HostBinding, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return HostBinding{}, err
	}
	defer rollback(tx)
	bound, found, err := queryRow(ctx, tx, "SELECT host_id FROM host_names WHERE name = ?", []any{name}, scanValue[orchd.HostId])
	if err != nil {
		return HostBinding{}, err
	}
	missing := !found
	if found && bound != host.Id {
		return HostBinding{Kind: "mismatch", BoundID: bound}, nil
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO hosts (id, name, os, created_at) VALUES (?, ?, ?, ?) ON CONFLICT DO NOTHING", host.Id, host.Name, host.Os, now); err != nil {
		return HostBinding{}, err
	}
	if missing {
		if _, err = tx.ExecContext(ctx, "INSERT INTO host_names (name, host_id, bound_at) VALUES (?, ?, ?)", name, host.Id, now); err != nil {
			return HostBinding{}, err
		}
	}
	if err = tx.Commit(); err != nil {
		return HostBinding{}, err
	}
	return HostBinding{Kind: "bound"}, nil
}

// HostIDOfName returns the host id a settings name is bound to, or null before that host first answered.
func (s *Store) HostIDOfName(ctx context.Context, name string) (*orchd.HostId, error) {
	id, found, err := queryRow(ctx, s.db, "SELECT host_id FROM host_names WHERE name = ?", []any{name}, scanValue[orchd.HostId])
	if err != nil || !found {
		return nil, err
	}
	return &id, nil
}

// UnbindHostName forgets which host a name meant, so the next host to answer on its route binds it.
func (s *Store) UnbindHostName(ctx context.Context, name string) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM host_names WHERE name = ?", name)
	return err
}

// HostEventCursor returns this orchd's place in a host's event log, or null when it holds none.
func (s *Store) HostEventCursor(ctx context.Context, hostID orchd.HostId) (*orchd.EventLogPlace, error) {
	cursor, found, err := queryRow(ctx, s.db, "SELECT seq, log FROM host_event_cursors WHERE host_id = ?", []any{hostID}, func(scan func(dest ...any) error) (orchd.EventLogPlace, error) {
		var cursor orchd.EventLogPlace
		err := scan(&cursor.Seq, &cursor.Log)
		return cursor, err
	})
	if err != nil || !found {
		return nil, err
	}
	return &cursor, nil
}

// SetHostEventCursor records that every event in a host's log up to cursor has been taken.
func (s *Store) SetHostEventCursor(ctx context.Context, hostID orchd.HostId, cursor orchd.EventLogPlace) error {
	_, err := s.db.ExecContext(ctx, "INSERT INTO host_event_cursors (host_id, seq, log) VALUES (?, ?, ?) ON CONFLICT (host_id) DO UPDATE SET seq = excluded.seq, log = excluded.log", hostID, cursor.Seq, cursor.Log)
	return err
}

// ForgetHostEventCursor drops this orchd's place in a host's event log: it no longer continues there.
func (s *Store) ForgetHostEventCursor(ctx context.Context, hostID orchd.HostId) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM host_event_cursors WHERE host_id = ?", hostID)
	return err
}

func closeOpenLink(ctx context.Context, tx *sql.Tx, hostID orchd.HostId, at int64) error {
	since, found, err := queryRow(ctx, tx, "SELECT since FROM host_links WHERE host_id = ? AND until IS NULL", []any{hostID}, scanValue[int64])
	if err != nil {
		return err
	}
	if !found {
		return nil
	}
	if since == math.MaxInt64 {
		return fmt.Errorf("host link start cannot be incremented")
	}
	if at < since+1 {
		at = since + 1
	}
	_, err = tx.ExecContext(ctx, "UPDATE host_links SET until = ? WHERE host_id = ? AND until IS NULL", at, hostID)
	return err
}

// OpenHostLink records that the link to a host came up.
func (s *Store) OpenHostLink(ctx context.Context, hostID orchd.HostId, now int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer rollback(tx)
	if err := closeOpenLink(ctx, tx, hostID, now); err != nil {
		return err
	}
	since, found, err := queryRow(ctx, tx, "SELECT until FROM host_links WHERE host_id = ? ORDER BY since DESC LIMIT 1", []any{hostID}, scanValue[sql.NullInt64])
	if err != nil {
		return err
	}
	openedAt := now
	if found && since.Valid && since.Int64 > openedAt {
		openedAt = since.Int64
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO host_links (host_id, since, until, last_seen) VALUES (?, ?, NULL, ?)", hostID, openedAt, openedAt); err != nil {
		return err
	}
	return tx.Commit()
}

// TouchHostLink records that the far side of an open link answered at now.
func (s *Store) TouchHostLink(ctx context.Context, hostID orchd.HostId, now int64) error {
	_, err := s.db.ExecContext(ctx, "UPDATE host_links SET last_seen = ? WHERE host_id = ? AND until IS NULL", now, hostID)
	return err
}

// CloseHostLink records that the link to a host went down at now.
func (s *Store) CloseHostLink(ctx context.Context, hostID orchd.HostId, now int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer rollback(tx)
	if err := closeOpenLink(ctx, tx, hostID, now); err != nil {
		return err
	}
	return tx.Commit()
}

// CloseOrphanedHostLinks closes every link a previous orchd left open at the last instant each was seen.
func (s *Store) CloseOrphanedHostLinks(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer rollback(tx)
	type openLink struct {
		id       orchd.HostId
		lastSeen int64
	}
	links, err := queryRows(ctx, tx, "SELECT host_id, last_seen FROM host_links WHERE until IS NULL", nil, func(scan func(dest ...any) error) (openLink, error) {
		var link openLink
		err := scan(&link.id, &link.lastSeen)
		return link, err
	})
	if err != nil {
		return err
	}
	for _, link := range links {
		if err := closeOpenLink(ctx, tx, link.id, link.lastSeen); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// EnsureHost records a host if it has not already been recorded.
func (s *Store) EnsureHost(ctx context.Context, host orchd.HostIdentity, createdAt int64) error {
	return s.WithTransaction(ctx, func(tx *sql.Tx) error { return EnsureHostIn(ctx, tx, host, createdAt) })
}

// EnsureHostIn records a host inside tx if it has not already been recorded.
func EnsureHostIn(ctx context.Context, tx *sql.Tx, host orchd.HostIdentity, createdAt int64) error {
	_, err := tx.ExecContext(ctx, "INSERT INTO hosts (id, name, os, created_at) VALUES (?, ?, ?, ?) ON CONFLICT DO NOTHING", host.Id, host.Name, host.Os, createdAt)
	return err
}

// EnsureHostPlexer records the currently installed version for one host/plexer pair. Upgrading closes the old interval before opening exactly one new row.
func (s *Store) EnsureHostPlexer(ctx context.Context, hostID orchd.HostId, plexerID, version string, since int64) error {
	normalized := strings.TrimSpace(version)
	if normalized == "" {
		return fmt.Errorf("host plexer version must not be empty")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer rollback(tx)
	current, found, err := queryRow(ctx, tx, "SELECT since, version FROM host_plexers WHERE host_id = ? AND plexer_id = ? AND until IS NULL", []any{hostID, plexerID}, func(scan func(dest ...any) error) (struct {
		since   int64
		version string
	}, error) {
		var current struct {
			since   int64
			version string
		}
		err := scan(&current.since, &current.version)
		return current, err
	})
	if err != nil {
		return err
	}
	if found && current.version == normalized {
		return tx.Commit()
	}
	at := since
	if found && current.since >= at {
		at = current.since + 1
	}
	if found {
		if _, err := tx.ExecContext(ctx, "UPDATE host_plexers SET until = ? WHERE host_id = ? AND plexer_id = ? AND until IS NULL", at, hostID, plexerID); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO host_plexers (host_id, plexer_id, since, until, version) VALUES (?, ?, ?, NULL, ?)", hostID, plexerID, at, normalized); err != nil {
		return err
	}
	return tx.Commit()
}

// HostPlexers returns host plexer history, or only the current open row when requested.
func (s *Store) HostPlexers(ctx context.Context, hostID *orchd.HostId, plexerID *string) ([]HostPlexerRecord, error) {
	query := "SELECT " + HostPlexersColumns + " FROM host_plexers"
	var conditions []string
	var args []any
	if hostID != nil {
		conditions = append(conditions, "host_id = ?")
		args = append(args, *hostID)
	}
	if plexerID != nil {
		conditions = append(conditions, "plexer_id = ?")
		args = append(args, *plexerID)
	}
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}
	query += " ORDER BY host_id, plexer_id, since"
	return queryRecords(ctx, s.db, query, args, ScanHostPlexers, func(row HostPlexersRow) (HostPlexerRecord, error) {
		return HostPlexerRecord{HostID: row.HostID, PlexerID: row.PlexerID, Since: row.Since, Until: row.Until, Version: row.Version}, nil
	})
}

// LatestHostLink returns the latest recorded link for a host, or null if none exists.
func (s *Store) LatestHostLink(ctx context.Context, hostID orchd.HostId) (*HostLinkRecord, error) {
	return queryRecord(ctx, s.db, "SELECT since, until, last_seen FROM host_links WHERE host_id = ? ORDER BY since DESC LIMIT 1", []any{hostID}, func(scan func(dest ...any) error) (HostLinkRecord, error) {
		var link HostLinkRecord
		err := scan(&link.Since, &link.Until, &link.LastSeen)
		return link, err
	}, func(link HostLinkRecord) (HostLinkRecord, error) { return link, nil })
}

// HostOffline reports whether a host's link is down, with when the host was last seen; null while its link is up.
func (s *Store) HostOffline(ctx context.Context, hostID orchd.HostId) (*HostOffline, error) {
	link, err := s.LatestHostLink(ctx, hostID)
	if err != nil || link == nil {
		return &HostOffline{}, err
	}
	if link.Until == nil {
		return nil, nil
	}
	return &HostOffline{LastSeen: &link.LastSeen}, nil
}

// LinkedHosts returns every linked host by id, with the name it is bound to.
func (s *Store) LinkedHosts(ctx context.Context) (map[orchd.HostId]LinkedHost, error) {
	return linkedHostsOf(ctx, s.db)
}

// LinkedHostsIn is LinkedHosts inside tx.
func LinkedHostsIn(ctx context.Context, tx *sql.Tx) (map[orchd.HostId]LinkedHost, error) {
	return linkedHostsOf(ctx, tx)
}

// linkedHostsOf reads every linked host by id.
func linkedHostsOf(ctx context.Context, q queryer) (map[orchd.HostId]LinkedHost, error) {
	rows, err := queryRows(ctx, q, "SELECT host_id, name FROM host_names", nil, func(scan func(dest ...any) error) (LinkedHost, error) {
		var host LinkedHost
		err := scan(&host.ID, &host.Name)
		return host, err
	})
	if err != nil {
		return nil, err
	}
	result := make(map[orchd.HostId]LinkedHost)
	for _, host := range rows {
		result[host.ID] = host
	}
	return result, nil
}

func rollback(tx *sql.Tx) { _ = tx.Rollback() }
