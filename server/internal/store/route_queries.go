package store

import (
	"context"
	"fmt"
	"strconv"
)

func (s *Store) QueryRoots(ctx context.Context, opts RootQueryOptions) (PaginatedRoots, error) {
	resp := PaginatedRoots{}
	limit := opts.Limit
	if limit <= 0 || limit > 5000 {
		limit = 50
	}
	fetchLimit := limit + 1 // fetch 1 more than asked for to know if we have another page to query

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
			return resp, fmt.Errorf("invalid hex hash: %w", err)
		}
		// SQLite stores 64-bit ints as signed int64, cast for bit-pattern match
		query += " AND hash = ?"
		args = append(args, int64(parsedHash))
	}

	query += `
		ORDER BY period DESC, hits DESC, hash DESC
		LIMIT ? OFFSET ?;
	`
	args = append(args, fetchLimit, opts.Offset)

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return resp, fmt.Errorf("querying roots: %w", err)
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
			return resp, fmt.Errorf("scanning root row: %w", err)
		}

		// Direct assignment to HexHash
		r.Hash = HexHash(rawHash)
		roots = append(roots, r)
	}

	if err := rows.Err(); err != nil {
		return resp, fmt.Errorf("rows iteration error: %w", err)
	}
	resp.Result = roots
	// we had the extra result indicating another page will exist
	if len(roots) > limit {
		resp.HasMore = true
		// drop the last element to match the expected response size
		resp.Result = resp.Result[:limit]
		// then using the actual last returned element, setup the cursor
		// this means the next result will be offset by this last element, starting at the limit+1 like we want
		last := resp.Result[limit-1]
		resp.Cursor = fmt.Sprintf("%d:%d:%s", last.Period, last.Hits, last.Hash)
	}
	return resp, nil
}
