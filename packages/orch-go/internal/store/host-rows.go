package store

import (
	"context"
	"database/sql"
	"fmt"
	"math"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// hostBinding is what binding a settings name to the host that answered on its route decided.
type hostBinding struct {
	Kind    string       `json:"kind"`
	BoundID orchd.HostId `json:"boundId,omitempty"`
}

// hostLinkRecord is one recorded stretch of time orch held a live link to a host.
type hostLinkRecord struct {
	Since    int64                 `json:"since"`
	Until    orchd.Optional[int64] `json:"until"`
	LastSeen int64                 `json:"lastSeen"`
}

// hostOffline reports when a host was last seen, or null when its link is up.
type hostOffline struct {
	LastSeen orchd.Optional[int64] `json:"lastSeen"`
}

// hostPlexerRecord is one host's installed plexer version over an interval.
type hostPlexerRecord struct {
	HostID   orchd.HostId          `json:"hostId"`
	PlexerID types.BackendId       `json:"plexerId"`
	Since    int64                 `json:"since"`
	Until    orchd.Optional[int64] `json:"until"`
	Version  string                `json:"version"`
}

// LinkedHost is a host orch reaches over a link: its id, and the name settings gives it.
type LinkedHost struct {
	ID   orchd.HostId `json:"id"`
	Name string       `json:"name"`
}

// BindHostName binds name to the host that answered as host. The first answer binds the name;
// a later answer from another id is a different machine and is refused.
func (s *Store) BindHostName(ctx context.Context, name string, host orchd.HostIdentity, now int64) (hostBinding, error) {
	binding := hostBinding{Kind: "bound"}
	err := s.Atomically(ctx, func(ctx context.Context) error {
		bound, found, err := queryRow(ctx, s.db, stmt("SELECT host_id FROM host_names WHERE name = ?", name), scanValue[orchd.HostId])
		if err != nil {
			return err
		}
		if found && bound != host.Id {
			binding = hostBinding{Kind: "mismatch", BoundID: bound}
			return nil
		}
		if _, err := s.db.Exec(ctx, stmt("INSERT INTO hosts (id, name, os, created_at) VALUES (?, ?, ?, ?) ON CONFLICT DO NOTHING", host.Id, host.Name, host.Os, now)); err != nil {
			return err
		}
		if !found {
			_, err = s.db.Exec(ctx, stmt("INSERT INTO host_names (name, host_id, bound_at) VALUES (?, ?, ?)", name, host.Id, now))
		}
		return err
	})
	return binding, err
}

// HostIDOfName returns the host id a settings name is bound to, or null before that host first answered.
func (s *Store) HostIDOfName(ctx context.Context, name string) (orchd.Optional[orchd.HostId], error) {
	id, found, err := queryRow(ctx, s.db, stmt("SELECT host_id FROM host_names WHERE name = ?", name), scanValue[orchd.HostId])
	if err != nil || !found {
		return orchd.Optional[orchd.HostId]{}, err
	}
	return orchd.Some(id), nil
}

// UnbindHostName forgets which host a name meant, so the next host to answer on its route binds it.
func (s *Store) UnbindHostName(ctx context.Context, name string) error {
	_, err := s.db.Exec(ctx, stmt("DELETE FROM host_names WHERE name = ?", name))
	return err
}

// HostEventCursor returns this orchd's place in a host's event log, or null when it holds none.
func (s *Store) HostEventCursor(ctx context.Context, hostID orchd.HostId) (*orchd.EventLogPlace, error) {
	cursor, found, err := queryRow(ctx, s.db, stmt("SELECT seq, log FROM host_event_cursors WHERE host_id = ?", hostID), func(scan scanRow) (orchd.EventLogPlace, error) {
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
	_, err := s.db.Exec(ctx, stmt("INSERT INTO host_event_cursors (host_id, seq, log) VALUES (?, ?, ?) ON CONFLICT (host_id) DO UPDATE SET seq = excluded.seq, log = excluded.log", hostID, cursor.Seq, cursor.Log))
	return err
}

// ForgetHostEventCursor drops this orchd's place in a host's event log: it no longer continues there.
func (s *Store) ForgetHostEventCursor(ctx context.Context, hostID orchd.HostId) error {
	_, err := s.db.Exec(ctx, stmt("DELETE FROM host_event_cursors WHERE host_id = ?", hostID))
	return err
}

func closeOpenLink(ctx context.Context, tx queryer, hostID orchd.HostId, at int64) error {
	since, found, err := queryRow(ctx, tx, stmt("SELECT since FROM host_links WHERE host_id = ? AND until IS NULL", hostID), scanValue[int64])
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
	_, err = tx.Exec(ctx, stmt("UPDATE host_links SET until = ? WHERE host_id = ? AND until IS NULL", at, hostID))
	return err
}

// OpenHostLink records that the link to a host came up.
func (s *Store) OpenHostLink(ctx context.Context, hostID orchd.HostId, now int64) error {
	return s.Atomically(ctx, func(ctx context.Context) error {
		if err := closeOpenLink(ctx, s.db, hostID, now); err != nil {
			return err
		}
		since, found, err := queryRow(ctx, s.db, stmt("SELECT until FROM host_links WHERE host_id = ? ORDER BY since DESC LIMIT 1", hostID), scanValue[sql.NullInt64])
		if err != nil {
			return err
		}
		openedAt := now
		if found && since.Valid && since.Int64 > openedAt {
			openedAt = since.Int64
		}
		_, err = s.db.Exec(ctx, stmt("INSERT INTO host_links (host_id, since, until, last_seen) VALUES (?, ?, NULL, ?)", hostID, openedAt, openedAt))
		return err
	})
}

// TouchHostLink records that the far side of an open link answered at now.
func (s *Store) TouchHostLink(ctx context.Context, hostID orchd.HostId, now int64) error {
	_, err := s.db.Exec(ctx, stmt("UPDATE host_links SET last_seen = ? WHERE host_id = ? AND until IS NULL", now, hostID))
	return err
}

// CloseHostLink records that the link to a host went down at now.
func (s *Store) CloseHostLink(ctx context.Context, hostID orchd.HostId, now int64) error {
	return s.Atomically(ctx, func(ctx context.Context) error {
		return closeOpenLink(ctx, s.db, hostID, now)
	})
}

// CloseOrphanedHostLinks closes every link a previous orchd left open at the last instant each was seen.
func (s *Store) CloseOrphanedHostLinks(ctx context.Context) error {
	return s.Atomically(ctx, func(ctx context.Context) error {
		type openLink struct {
			id       orchd.HostId
			lastSeen int64
		}
		links, err := queryRows(ctx, s.db, stmt("SELECT host_id, last_seen FROM host_links WHERE until IS NULL"), func(scan scanRow) (openLink, error) {
			var link openLink
			err := scan(&link.id, &link.lastSeen)
			return link, err
		})
		if err != nil {
			return err
		}
		for _, link := range links {
			if err := closeOpenLink(ctx, s.db, link.id, link.lastSeen); err != nil {
				return err
			}
		}
		return nil
	})
}

// ensureHost records a host if it has not already been recorded.
func (s *Store) ensureHost(ctx context.Context, host orchd.HostIdentity, createdAt int64) error {
	return s.Atomically(ctx, func(ctx context.Context) error { return ensureHost(ctx, s.db, host, createdAt) })
}

// ensureHost records a host if it has not already been recorded.
func ensureHost(ctx context.Context, q queryer, host orchd.HostIdentity, createdAt int64) error {
	_, err := q.Exec(ctx, stmt("INSERT INTO hosts (id, name, os, created_at) VALUES (?, ?, ?, ?) ON CONFLICT DO NOTHING", host.Id, host.Name, host.Os, createdAt))
	return err
}

// ensureHostPlexer records the currently installed version for one host/plexer pair. Upgrading closes the old interval before opening exactly one new row.
func (s *Store) ensureHostPlexer(ctx context.Context, hostID orchd.HostId, plexerID types.BackendId, version string, since int64) error {
	normalized := js.Trim(version)
	if normalized == "" {
		return fmt.Errorf("host plexer version must not be empty")
	}
	return s.Atomically(ctx, func(ctx context.Context) error {
		current, found, err := queryRow(ctx, s.db, stmt("SELECT since, version FROM host_plexers WHERE host_id = ? AND plexer_id = ? AND until IS NULL", hostID, plexerID), func(scan scanRow) (struct {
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
			return nil
		}
		at := since
		if found && current.since >= at {
			at = current.since + 1
		}
		if found {
			if _, err := s.db.Exec(ctx, stmt("UPDATE host_plexers SET until = ? WHERE host_id = ? AND plexer_id = ? AND until IS NULL", at, hostID, plexerID)); err != nil {
				return err
			}
		}
		if _, err := s.db.Exec(ctx, stmt("INSERT INTO host_plexers (host_id, plexer_id, since, until, version) VALUES (?, ?, ?, NULL, ?)", hostID, plexerID, at, normalized)); err != nil {
			return err
		}
		return nil
	})
}

// hostPlexers returns host plexer history, or only the current open row when requested.
func (s *Store) hostPlexers(ctx context.Context, hostID *orchd.HostId, plexerID *types.BackendId) ([]hostPlexerRecord, error) {
	query := stmt("SELECT " + HostPlexersColumns + " FROM host_plexers")
	var conditions []statement
	if hostID != nil {
		conditions = append(conditions, stmt("host_id = ?", *hostID))
	}
	if plexerID != nil {
		conditions = append(conditions, stmt("plexer_id = ?", *plexerID))
	}
	if len(conditions) > 0 {
		where := joinStatements(conditions, " AND ")
		query = query.and(" WHERE ").and(where.text, where.args...)
	}
	query = query.and(" ORDER BY host_id, plexer_id, since")
	return queryRecords(ctx, s.db, query, ScanHostPlexers, func(row HostPlexersRow) (hostPlexerRecord, error) {
		return hostPlexerRecord{HostID: orchd.HostId(row.HostID), PlexerID: types.BackendId(row.PlexerID), Since: row.Since, Until: row.Until, Version: row.Version}, nil
	})
}

// LatestHostLink returns the latest recorded link for a host, or null if none exists.
func (s *Store) LatestHostLink(ctx context.Context, hostID orchd.HostId) (*hostLinkRecord, error) {
	return queryRecord(ctx, s.db, stmt("SELECT since, until, last_seen FROM host_links WHERE host_id = ? ORDER BY since DESC LIMIT 1", hostID), func(scan scanRow) (hostLinkRecord, error) {
		var link hostLinkRecord
		var until sql.Null[int64]
		err := scan(&link.Since, &until, &link.LastSeen)
		link.Until = held(until)
		return link, err
	}, func(link hostLinkRecord) (hostLinkRecord, error) { return link, nil })
}

// hostOffline reports whether a host's link is down, with when the host was last seen; null while its link is up.
func (s *Store) HostOffline(ctx context.Context, hostID orchd.HostId) (*hostOffline, error) {
	link, err := s.LatestHostLink(ctx, hostID)
	if err != nil || link == nil {
		return &hostOffline{}, err
	}
	if !link.Until.Set {
		return nil, nil
	}
	return &hostOffline{LastSeen: orchd.Some(link.LastSeen)}, nil
}

// LinkedHosts returns every linked host by id, with the name it is bound to.
func (s *Store) LinkedHosts(ctx context.Context) (map[orchd.HostId]LinkedHost, error) {
	return linkedHostsOf(ctx, s.db)
}

// linkedHostsOf reads every linked host by id.
func linkedHostsOf(ctx context.Context, q queryer) (map[orchd.HostId]LinkedHost, error) {
	rows, err := queryRows(ctx, q, stmt("SELECT host_id, name FROM host_names"), func(scan scanRow) (LinkedHost, error) {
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
