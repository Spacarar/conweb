package store

import (
	"context"
	"fmt"
	"strconv"
)

func (s *Store) QueryRoots(ctx context.Context, opts RootQueryOptions) ([]RootRecord, error) {
	limit := opts.Limit
	if limit <= 0 || limit > 5000 {
		limit = 50
	}

	// Base query
	query := `
		SELECT
			hash, rle, period, hits, min_steps, max_steps
		FROM roots
		WHERE period >= ? AND hits >= ?
	`
	args := []any{opts.MinPeriod, opts.MinHits}

	// Optional filter by exact hex hash
	if opts.Hash != "" {
		parsedHash, err := strconv.ParseUint(opts.Hash, 16, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid hex hash: %w", err)
		}
		// SQLite stores 64-bit ints as signed int64, cast for bit-pattern match
		query += " AND hash = ?"
		args = append(args, int64(parsedHash))
	}

	query += `
		ORDER BY period DESC, hits DESC
		LIMIT ? OFFSET ?;
	`
	args = append(args, limit, opts.Offset)

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("querying roots: %w", err)
	}
	defer rows.Close()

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

		// Direct assignment to HexHash
		r.Hash = HexHash(rawHash)
		roots = append(roots, r)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return roots, nil
}