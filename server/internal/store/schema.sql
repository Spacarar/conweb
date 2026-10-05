PRAGMA journal_mode = WAL; -- enable simultaneous reads and writes using write-ahead logging
PRAGMA synchronous = NORMAL; -- could change to OFF for slightly improved speeds if we don't care about loss on crashes
PRAGMA busy_timeout = 5000;
PRAGMA foreign_keys = ON;

-- these actually seem to slow things down when I was just trying them out? as well as sync-off?
-- PRAGMA cache_size = -64000; -- Use ~64MB of RAM for the page cache
-- PRAGMA temp_store = MEMORY; -- Keep temporary tables/indices in memory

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

CREATE INDEX IF NOT EXISTS idx_roots_period ON roots(period);
CREATE INDEX IF NOT EXISTS idx_roots_hits ON roots(hits);
CREATE INDEX IF NOT EXISTS idx_seeds_root_hash ON seeds(root_hash);
CREATE INDEX IF NOT EXISTS idx_seeds_steps ON seeds(steps_to_root);