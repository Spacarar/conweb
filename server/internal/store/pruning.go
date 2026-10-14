package store

import (
	"context"
	"fmt"
)

func (s *Store) CleanBoringRoots(ctx context.Context, minHits, minPeriod int) (int64, error) {
	var totalSeeds, totalRoots int64
	// Batch delete from seeds
	for {
		select {
		case <-ctx.Done():
			return totalRoots, ctx.Err()
		default:
		}

		res, err := s.db.ExecContext(ctx, `
			DELETE FROM seeds
			WHERE hash IN (
				SELECT s.hash FROM seeds s
				JOIN roots r ON s.root_hash = r.hash
				WHERE r.hits <= ? AND r.period <= ?
				LIMIT 10000
			);
		`, minHits, minPeriod)
		if err != nil {
			return totalRoots, fmt.Errorf("failed deleting seeds batch: %w", err)
		}

		affected, _ := res.RowsAffected()
		totalSeeds += affected
		fmt.Printf("Pruned %d seeds so far\n", totalSeeds)
		if affected == 0 {
			break
		}
	}

	// Batch delete from roots
	for {
		select {
		case <-ctx.Done():
			return totalRoots, ctx.Err()
		default:
		}

		res, err := s.db.ExecContext(ctx, `
			DELETE FROM roots
			WHERE hash IN (
				SELECT hash FROM roots
				WHERE hits <= ? AND period <= ?
				LIMIT 10000
			);
		`, minHits, minPeriod)
		if err != nil {
			return totalRoots, fmt.Errorf("failed deleting roots batch: %w", err)
		}

		affected, _ := res.RowsAffected()
		totalRoots += affected
		fmt.Printf("Pruned %d roots so far\n", totalRoots)
		if affected == 0 {
			break
		}
	}

	return totalRoots, nil
}
