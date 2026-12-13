package store

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

const grantIDAlphabet = "0123456789abcdefghijklmnopqrstuvwxyz"

func grantDigest(action types.GrantAction) (string, error) {
	keys := make([]string, 0, len(action.Params))
	for key := range action.Params {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	fields := make([][2]string, 0, len(keys))
	for _, key := range keys {
		fields = append(fields, [2]string{key, action.Params[key]})
	}
	encoded, err := json.Marshal([]any{action.Kind, fields})
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(encoded)
	return hex.EncodeToString(sum[:]), nil
}

func mintGrantRequestID() (string, error) {
	bytes := make([]byte, 8)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	var id strings.Builder
	for _, b := range bytes {
		id.WriteByte(grantIDAlphabet[int(b)%len(grantIDAlphabet)])
	}
	return id.String(), nil
}

// SelectGrantLayer returns which layer approves grants, or null until the human chooses.
func (s *Store) SelectGrantLayer(ctx context.Context) (*types.GrantLayer, error) {
	var layer string
	err := s.db.QueryRowContext(ctx, "SELECT layer FROM grant_choice WHERE id = 1").Scan(&layer)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	value := types.GrantLayer(layer)
	if value != types.GrantLayerOrch && value != types.GrantLayerGarm {
		return nil, fmt.Errorf("grant_choice holds '%s', which is no layer orch knows", layer)
	}
	return &value, nil
}

// ChooseGrantLayer records which layer approves grants.
func (s *Store) ChooseGrantLayer(ctx context.Context, layer types.GrantLayer, now int64) error {
	_, err := s.db.ExecContext(ctx, "INSERT INTO grant_choice (id, layer, chosen_at) VALUES (1, ?, ?) ON CONFLICT(id) DO UPDATE SET layer = excluded.layer, chosen_at = excluded.chosen_at", layer, now)
	return err
}

func grantRequest(ctx context.Context, q interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}, row GrantRequestsRow) (*orchd.GrantRequest, error) {
	if !policy.IsGrantKind(row.Kind) {
		return nil, nil
	}
	params, err := q.QueryContext(ctx, "SELECT name, value FROM grant_request_params WHERE request_id = ? ORDER BY name", row.ID)
	if err != nil {
		return nil, err
	}
	defer params.Close()
	values := make(map[string]string)
	for params.Next() {
		var name, value string
		if err := params.Scan(&name, &value); err != nil {
			return nil, err
		}
		values[name] = value
	}
	if err := params.Err(); err != nil {
		return nil, err
	}
	return &orchd.GrantRequest{Id: row.ID, Kind: orchd.GrantKind(row.Kind), Params: values, RequestedBy: row.RequestedBy, RequestedAt: float64(row.RequestedAt)}, nil
}

func (s *Store) grantRequests(ctx context.Context, condition string, args ...any) ([]*orchd.GrantRequest, error) {
	query := "SELECT " + GrantRequestsColumns + " FROM grant_requests r LEFT JOIN grant_decisions d ON d.request_id = r.id WHERE d.request_id IS NULL"
	if condition != "" {
		query += " AND " + condition
	}
	query += " ORDER BY r.requested_at DESC"
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	pending := make([]GrantRequestsRow, 0)
	for rows.Next() {
		row, err := ScanGrantRequests(rows.Scan)
		if err != nil {
			return nil, err
		}
		pending = append(pending, row)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	result := make([]*orchd.GrantRequest, 0, len(pending))
	for _, row := range pending {
		value, err := grantRequest(ctx, s.db, row)
		if err != nil {
			return nil, err
		}
		if value != nil {
			result = append(result, value)
		}
	}
	return result, nil
}

// PendingGrantRequests returns requests no one has decided, newest first.
func (s *Store) PendingGrantRequests(ctx context.Context) ([]*orchd.GrantRequest, error) {
	return s.grantRequests(ctx, "")
}

// PendingGrantFor returns the pending request for exactly action, if one waits.
func (s *Store) PendingGrantFor(ctx context.Context, action types.GrantAction) (*orchd.GrantRequest, error) {
	digest, err := grantDigest(action)
	if err != nil {
		return nil, err
	}
	values, err := s.grantRequests(ctx, "r.digest = ?", digest)
	if err != nil {
		return nil, err
	}
	if len(values) == 0 {
		return nil, nil
	}
	return values[0], nil
}

// RecordGrantRequest records an action requested by a caller.
func (s *Store) RecordGrantRequest(ctx context.Context, action types.GrantAction, requestedBy *string, now int64) (*orchd.GrantRequest, error) {
	id, err := mintGrantRequestID()
	if err != nil {
		return nil, err
	}
	digest, err := grantDigest(action)
	if err != nil {
		return nil, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer rollback(tx)
	if _, err = tx.ExecContext(ctx, "INSERT INTO grant_requests (id, digest, kind, requested_by, requested_at) VALUES (?, ?, ?, ?, ?)", id, digest, action.Kind, requestedBy, now); err != nil {
		return nil, err
	}
	keys := make([]string, 0, len(action.Params))
	for key := range action.Params {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		if _, err = tx.ExecContext(ctx, "INSERT INTO grant_request_params (request_id, name, value) VALUES (?, ?, ?)", id, key, action.Params[key]); err != nil {
			return nil, err
		}
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return &orchd.GrantRequest{Id: id, Kind: orchd.GrantKind(action.Kind), Params: action.Params, RequestedBy: requestedBy, RequestedAt: float64(now)}, nil
}

// GrantRequestState reports whether a request is unknown, pending, or decided.
func (s *Store) GrantRequestState(ctx context.Context, id string) (string, error) {
	var decided sql.NullString
	err := s.db.QueryRowContext(ctx, "SELECT d.request_id FROM grant_requests r LEFT JOIN grant_decisions d ON d.request_id = r.id WHERE r.id = ?", id).Scan(&decided)
	if errors.Is(err, sql.ErrNoRows) {
		return "unknown", nil
	}
	if err != nil {
		return "", err
	}
	if decided.Valid {
		return "decided", nil
	}
	return "pending", nil
}

// DecideGrantRequest records the decision on a pending request.
func (s *Store) DecideGrantRequest(ctx context.Context, id, decision string, now int64, expiresAt *int64) error {
	_, err := s.db.ExecContext(ctx, "INSERT INTO grant_decisions (request_id, decision, decided_at, expires_at) VALUES (?, ?, ?, ?)", id, decision, now, expiresAt)
	return err
}

// AdmissibleGrant returns the oldest unspent, unexpired approval of exactly action.
func (s *Store) AdmissibleGrant(ctx context.Context, action types.GrantAction, now int64) (*string, error) {
	return AdmissibleGrantIn(ctx, s.db, action, now)
}

// AdmissibleGrantIn returns the oldest unspent, unexpired approval of exactly action.
func AdmissibleGrantIn(ctx context.Context, q interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, action types.GrantAction, now int64) (*string, error) {
	digest, err := grantDigest(action)
	if err != nil {
		return nil, err
	}
	var id string
	err = q.QueryRowContext(ctx, "SELECT r.id FROM grant_requests r INNER JOIN grant_decisions d ON d.request_id = r.id LEFT JOIN grant_spends s ON s.request_id = r.id WHERE r.digest = ? AND d.decision = 'approve' AND d.expires_at > ? AND s.request_id IS NULL ORDER BY d.decided_at LIMIT 1", digest, now).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &id, nil
}

// SpendGrant spends approval id once.
func (s *Store) SpendGrant(ctx context.Context, id string, spentBy *string, now int64) error {
	return spendGrant(ctx, s.db, id, spentBy, now)
}

// SpendGrantIn spends approval id once.
func SpendGrantIn(ctx context.Context, tx *sql.Tx, id string, spentBy *string, now int64) error {
	return spendGrant(ctx, tx, id, spentBy, now)
}

func spendGrant(ctx context.Context, execer interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}, id string, spentBy *string, now int64) error {
	_, err := execer.ExecContext(ctx, "INSERT INTO grant_spends (request_id, spent_by, spent_at) VALUES (?, ?, ?)", id, spentBy, now)
	return err
}
