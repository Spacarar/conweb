PRAGMA journal_mode = WAL; -- enable simultaneous reads and writes using write-ahead logging
PRAGMA synchronous = OFF;
PRAGMA busy_timeout = 5000;
PRAGMA foreign_keys = OFF;
PRAGMA cache_size = -128000; -- Use ~128MB of RAM for the page cache
PRAGMA temp_store = MEMORY; -- Keep temporary tables/indices in memory

CREATE TABLE IF NOT EXISTS roots (
    hash INTEGER PRIMARY KEY,
    rle TEXT NOT NULL,
    period INTEGER NOT NULL,
    hits INTEGER NOT NULL DEFAULT 1,
    min_steps INTEGER NOT NULL,
    max_steps INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS seeds (
    hash INTEGER PRIMARY KEY,
    rle TEXT NOT NULL,
    root_hash INTEGER NOT NULL,
    steps_to_root INTEGER NOT NULL,
    FOREIGN KEY(root_hash) REFERENCES roots(hash)
);

-- creating indexes during initial load means recomputing them when we add more data
-- this ends up making the whole process slow
-- if we know we're just going to be adding a bunch of data during a running period, then adding these after is more efficient
-- CREATE INDEX IF NOT EXISTS idx_roots_period ON roots(period);
-- CREATE INDEX IF NOT EXISTS idx_roots_hits ON roots(hits);
-- CREATE INDEX IF NOT EXISTS idx_seeds_root_hash ON seeds(root_hash);
-- CREATE INDEX IF NOT EXISTS idx_seeds_steps ON seeds(steps_to_root);