package store

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"

	"conweb/internal/conway"

	_ "github.com/mattn/go-sqlite3"
)

//go:embed schema.sql
var schemaSQL string

type Store struct {
	db *sql.DB
}

func Open(dbPath string) (*Store, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open sqlite database: %w", err)
	}

	db.SetMaxOpenConns(1)

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping sqlite database: %w", err)
	}

	if _, err := db.Exec(schemaSQL); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to execute schema: %w", err)
	}

	return &Store{db: db}, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) RecordBatch(ctx context.Context, batch []conway.SeedResult) error {
	if len(batch) == 0 {
		return nil
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin tx: %w", err)
	}
	defer tx.Rollback()

	// Prepared upsert for roots
	rootStmt, err := tx.PrepareContext(ctx, `
		INSERT INTO roots (hash, rle, period, hits, min_steps, max_steps)
		VALUES (?, ?, ?, 1, ?, ?)
		ON CONFLICT(hash) DO UPDATE SET
			hits = hits + 1,
			min_steps = MIN(min_steps, excluded.min_steps),
			max_steps = MAX(max_steps, excluded.max_steps);
	`)
	if err != nil {
		return fmt.Errorf("failed to prepare root stmt: %w", err)
	}
	defer rootStmt.Close()

	// Prepared insert for seeds
	seedStmt, err := tx.PrepareContext(ctx, `
		INSERT OR IGNORE INTO seeds (hash, rle, root_hash, steps_to_root)
		VALUES (?, ?, ?, ?);
	`)
	if err != nil {
		return fmt.Errorf("failed to prepare seed stmt: %w", err)
	}
	defer seedStmt.Close()

	// Execute all items in batch
	for _, res := range batch {
		// Roots table upsert
		_, err := rootStmt.ExecContext(ctx,
			int64(res.RootHash),
			res.RootRLE,
			res.Period,
			res.StepsTaken,
			res.StepsTaken,
		)
		if err != nil {
			return fmt.Errorf("failed to exec root stmt: %w", err)
		}

		// Seeds table insert
		_, err = seedStmt.ExecContext(ctx,
			int64(res.SeedHash),
			res.SeedRLE,
			int64(res.RootHash),
			res.StepsTaken,
		)
		if err != nil {
			return fmt.Errorf("failed to exec seed stmt: %w", err)
		}
	}

	return tx.Commit()
}

// Stats returns total root and seed counts stored in the database.
func (s *Store) Stats(ctx context.Context) (rootsCount int, seedsCount int, err error) {
	err = s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM roots").Scan(&rootsCount)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to count roots: %w", err)
	}

	err = s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM seeds").Scan(&seedsCount)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to count seeds: %w", err)
	}

	return rootsCount, seedsCount, nil
}

// CreateIndexes builds the secondary indexes used for fast API querying.
func (s *Store) CreateIndexes(ctx context.Context) error {
	query := `
		CREATE INDEX IF NOT EXISTS idx_roots_period ON roots(period);
		CREATE INDEX IF NOT EXISTS idx_roots_hits ON roots(hits);
		CREATE INDEX IF NOT EXISTS idx_seeds_root_hash ON seeds(root_hash);
		CREATE INDEX IF NOT EXISTS idx_seeds_steps ON seeds(steps_to_root);
		-- row value/tuple comparison to make fast pagination for roots list
		CREATE INDEX IF NOT EXISTS idx_roots_cursor ON roots(period DESC, hits DESC, hash DESC);
	`
	if _, err := s.db.ExecContext(ctx, query); err != nil {
		return fmt.Errorf("failed to create indexes: %w", err)
	}
	return nil
}

// DropIndexes removes secondary indexes to maximize bulk insert throughput.
func (s *Store) DropIndexes(ctx context.Context) error {
	query := `
		DROP INDEX IF EXISTS idx_roots_period;
		DROP INDEX IF EXISTS idx_roots_hits;
		DROP INDEX IF EXISTS idx_seeds_root_hash;
		DROP INDEX IF EXISTS idx_seeds_steps;
		DROP INDEX IF EXISTS idx_roots_cursor;
	`
	if _, err := s.db.ExecContext(ctx, query); err != nil {
		return fmt.Errorf("failed to drop indexes: %w", err)
	}
	return nil
}

func (s *Store) CleanBoringRoots(ctx context.Context) (numRemoved int64, err error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("failed to begin tx: %w", err)
	}
	defer tx.Rollback()

	filterArgs := "hits <= 1 AND period <= 2"

	seedQuery := fmt.Sprintf(`
		DELETE FROM seeds
		WHERE root_hash IN (
			SELECT hash FROM roots WHERE %s
		);
	`, filterArgs)
	_, err = tx.ExecContext(ctx, seedQuery)
	if err != nil {
		return 0, fmt.Errorf("Failed to delete boring seeds: %w", err)
	}

	rootQuery := fmt.Sprintf(`
		DELETE FROM roots
		WHERE %s;
	`, filterArgs)
	res, err := tx.ExecContext(ctx, rootQuery)
	if err != nil {
		return 0, fmt.Errorf("Failed to delete boring roots: %w", err)
	}

	numRemoved, err = res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("Failed to get affected rows: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("Failed to commit: %w", err)
	}

	return numRemoved, err
}
