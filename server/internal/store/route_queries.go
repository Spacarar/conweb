package store

import (
	"context"
	"fmt"
)

func (s *Store) QueryRoots(ctx context.Context, opts RootQueryOptions) ([]RootRecord, error) {
	// Sane defaults for pagination
	limit := opts.Limit
	if limit <= 0 || limit > 5000 {
		limit = 50 // default page size
	}

	query := `
		SELECT
			hash, rle, period, hits, min_steps, max_steps
		FROM roots
		WHERE period >= ? AND hits >= ?
		ORDER BY period DESC, hits DESC
		LIMIT ? OFFSET ?;
	`

	rows, err := s.db.QueryContext(ctx, query, opts.MinPeriod, opts.MinHits, limit, opts.Offset)
	if err != nil {
		return nil, fmt.Errorf("querying roots: %w", err)
	}
	defer rows.Close()

	// Pre-allocate slice with capacity up to limit to avoid slice resizing
	roots := make([]RootRecord, 0, limit)

	for rows.Next() {
		var r RootRecord
		var rawHash int64

		err := rows.Scan(
			&rawHash,
			&r.RLE,
			&r.Period,
			&r.Hits,
			&r.MinSteps,
			&r.MaxSteps,
		)
		if err != nil {
			return nil, fmt.Errorf("scanning root row: %w", err)
		}

		r.Hash = uint64(rawHash)
		roots = append(roots, r)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return roots, nil
}
