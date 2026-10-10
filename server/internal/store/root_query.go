package store

import (
	"context"
	"fmt"
	"strconv"
)

func (s *Store) QueryRoots(ctx context.Context, opts RootQueryOptions) (PaginatedResponse[RootRecord], error) {
	resp := PaginatedResponse[RootRecord]{}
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

	if opts.Cursor != "" {
		cursor, err := DecodeRootCursor(opts.Cursor)
		if err != nil {
			return resp, fmt.Errorf("malformed cursor: %w", err)
		}

		query += " AND (period, hits, hash) < (?, ?, ?)"
		args = append(args, cursor.Period, cursor.Hits, cursor.RawHash)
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

	type scannedRoot struct {
		record  RootRecord
		rawHash int64
	}

	items := make([]scannedRoot, 0, limit)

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
		items = append(items, scannedRoot{record: r, rawHash: rawHash})
	}

	if err := rows.Err(); err != nil {
		return resp, fmt.Errorf("rows iteration error: %w", err)
	}

	// we had the extra result indicating another page will exist
	if len(items) > limit {
		resp.HasMore = true
		// drop the last element to match the expected response size
		items = items[:limit]
		// then using the actual last returned element, setup the cursor
		// this means the next result will be offset by this last element, starting at the limit+1 like we want
		last := items[limit-1]
		nextCursor := RootCursor{
			Period:  last.record.Period,
			Hits:    last.record.Hits,
			RawHash: last.rawHash,
		}
		resp.Cursor = nextCursor.Encode()
	}
	for _, item := range items {
		resp.Result = append(resp.Result, item.record)
	}
	return resp, nil
}

func (s *Store) QueryRoot(ctx context.Context, hash string) (DataResponse[RootSeeds], error) {
	resp := DataResponse[RootSeeds]{}

	uintHash, err := strconv.ParseUint(hash, 16, 64)
	if err != nil {
		return resp, fmt.Errorf("Invalid hex hash argument %s: %w", hash, err)
	}
	queryHash := int64(uintHash)

	// query for the root information
	rootQuery := `SELECT hash, rle, period, hits, min_steps, max_steps FROM roots WHERE hash = ?;`
	err = s.db.QueryRowContext(ctx, rootQuery, queryHash).Scan(&resp.Result.Root)
	if err != nil {
		return resp, err
	}

	// query for seeds connecting to that root. for now no pagination, just all of them
	seedQuery := `SELECT hash, rle, steps_to_root FROM seeds WHERE root_hash = ?`
	seedRows, err := s.db.QueryContext(ctx, seedQuery, queryHash)
	if err != nil {
		return resp, err
	}
	for seedRows.Next() {
		var s SeedRecord
		var rawHash int64
		err := seedRows.Scan(
			&rawHash,
			&s.RLE,
			&s.StepsToRoot,
		)
		if err != nil {
			return resp, fmt.Errorf("Scanning seed row: %w", err)
		}
		s.Hash = HexHash(rawHash)
		resp.Result.Seeds = append(resp.Result.Seeds, s)
	}

	if err := seedRows.Err(); err != nil {
		return resp, fmt.Errorf("seed rows iteration error: %w", err)
	}

	return resp, nil
}
