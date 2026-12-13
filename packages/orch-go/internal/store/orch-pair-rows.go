package store

import (
	"context"
	"errors"
	"sort"
)

// OrchPair is two different leads, in the order the store keeps them.
type Pair struct {
	Low  string `json:"low"`
	High string `json:"high"`
}

// OrchPair returns the pair two leads make. A lead is never its own pair.
func OrchPair(first, second string) (Pair, error) {
	if first == second {
		return Pair{}, errors.New("name two different orchs: a lead is never paired with itself")
	}
	if first < second {
		return Pair{Low: first, High: second}, nil
	}
	return Pair{Low: second, High: first}, nil
}

// InsertOrchPair records a pair. Pairing two leads again changes nothing.
func (s *Store) InsertOrchPair(ctx context.Context, pair Pair, now int64) error {
	_, err := s.db.ExecContext(ctx, "INSERT INTO orch_pairs (low, high, paired_at) VALUES (?, ?, ?) ON CONFLICT DO NOTHING", pair.Low, pair.High, now)
	return err
}

// DeleteOrchPair removes a pair. False when the two leads were not paired.
func (s *Store) DeleteOrchPair(ctx context.Context, pair Pair) (bool, error) {
	result, err := s.db.ExecContext(ctx, "DELETE FROM orch_pairs WHERE low = ? AND high = ?", pair.Low, pair.High)
	if err != nil {
		return false, err
	}
	count, err := result.RowsAffected()
	return count > 0, err
}

// PairedOrchIDs returns the ids of every lead paired with this one.
func (s *Store) PairedOrchIDs(ctx context.Context, id string) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT "+OrchPairsColumns+" FROM orch_pairs WHERE low = ? OR high = ?", id, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := []string{}
	for rows.Next() {
		row, err := ScanOrchPairs(rows.Scan)
		if err != nil {
			return nil, err
		}
		if row.Low == id {
			ids = append(ids, row.High)
		} else {
			ids = append(ids, row.Low)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	sort.Strings(ids)
	return ids, nil
}
