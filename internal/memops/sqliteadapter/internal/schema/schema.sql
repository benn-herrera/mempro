-- The schema of a mempro SQLite store (mempro.db), the whole of what a new
-- store is created with. `.schema` in the sqlite3 shell prints it.
--
-- Current-state tables hold the store as it is now. Each change-tracked one
-- carries `seq`, the store-wide write sequence number of its row's last
-- write, and `prov`, the writer of that write (a turn, or an operation);
-- its triggers maintain both, and record every removed row's key in
-- `removals`. A day seal copies the rows written since the last seal into
-- the table's `_history` mirror and turns `removals` into tombstones.
-- History tables are insert-only.
--
-- Record columns hold the port's record as JSON; read one field with
-- `record ->> '$.state'`.

-- One row: the write sequence, the current writer, and the store's own
-- bookkeeping.
CREATE TABLE store_state (
    id          INTEGER PRIMARY KEY CHECK (id = 1),
    seq         INTEGER NOT NULL, -- the write sequence's last value
    prov        TEXT NOT NULL,    -- the writer the next writes belong to
    home_format INTEGER,          -- the home-format revision
    commit_day  INTEGER NOT NULL, -- the clock day of creation or of the latest committed turn
    last_turn   TEXT,             -- the last committed turn
    derived_seq INTEGER NOT NULL  -- the write sequence at the last derived rebuild
);

-- ---------- current state ----------

CREATE TABLE threads ( -- the thread registry
    id      TEXT PRIMARY KEY,
    project TEXT NOT NULL,
    record  TEXT NOT NULL,
    seq     INTEGER NOT NULL DEFAULT 0,
    prov    TEXT NOT NULL DEFAULT ''
);

CREATE TABLE thread_meta (
    id     TEXT PRIMARY KEY,
    record TEXT NOT NULL,
    seq    INTEGER NOT NULL DEFAULT 0,
    prov   TEXT NOT NULL DEFAULT ''
);

CREATE TABLE excerpts (
    thread_id TEXT NOT NULL,
    turn      INTEGER NOT NULL,
    text      TEXT NOT NULL, -- the excerpt's bytes as written
    seq       INTEGER NOT NULL DEFAULT 0,
    prov      TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (thread_id, turn)
);

CREATE TABLE projects (
    id        TEXT PRIMARY KEY,
    root_path TEXT NOT NULL,
    record    TEXT NOT NULL,
    seq       INTEGER NOT NULL DEFAULT 0,
    prov      TEXT NOT NULL DEFAULT ''
);

-- The *_hid columns are how far the archival's capture reached: the
-- thread's highest hid in each history table once its rows were captured.
-- The archived records are the latest non-tombstone rows at or below them.
CREATE TABLE archive_entries (
    thr_id          TEXT PRIMARY KEY,
    hash            TEXT NOT NULL, -- SHA-256 over the archived thread's records
    record          TEXT NOT NULL,
    threads_hid     INTEGER NOT NULL DEFAULT 0,
    thread_meta_hid INTEGER NOT NULL DEFAULT 0,
    excerpts_hid    INTEGER NOT NULL DEFAULT 0,
    seq             INTEGER NOT NULL DEFAULT 0,
    prov            TEXT NOT NULL DEFAULT ''
);

CREATE TABLE symbols ( -- derived
    symbol TEXT PRIMARY KEY,
    record TEXT NOT NULL,
    seq    INTEGER NOT NULL DEFAULT 0,
    prov   TEXT NOT NULL DEFAULT ''
);

CREATE TABLE digests ( -- derived
    project TEXT PRIMARY KEY,
    record  TEXT NOT NULL,
    seq     INTEGER NOT NULL DEFAULT 0,
    prov    TEXT NOT NULL DEFAULT ''
);

-- Tracked-file content is current state only: it never enters history.
CREATE TABLE tracked_files (
    thread_id TEXT NOT NULL,
    path      TEXT NOT NULL,
    record    TEXT NOT NULL,
    PRIMARY KEY (thread_id, path)
);

CREATE TABLE tracked_content (
    thread_id TEXT NOT NULL,
    id        TEXT NOT NULL, -- the content id
    data      BLOB NOT NULL,
    PRIMARY KEY (thread_id, id)
);

CREATE TABLE tracked_diffs (
    thread_id TEXT NOT NULL,
    from_id   TEXT NOT NULL,
    to_id     TEXT NOT NULL,
    data      BLOB NOT NULL,
    PRIMARY KEY (thread_id, from_id, to_id)
);

-- Keys removed since the last seal: k1, and k2 for a two-part key.
CREATE TABLE removals (
    tbl  TEXT NOT NULL,
    k1   TEXT NOT NULL,
    k2   TEXT NOT NULL DEFAULT '',
    seq  INTEGER NOT NULL,
    prov TEXT NOT NULL
);

-- ---------- change tracking ----------

CREATE TRIGGER threads_written AFTER INSERT ON threads BEGIN
    UPDATE store_state SET seq = seq + 1;
    UPDATE threads SET seq = (SELECT seq FROM store_state), prov = (SELECT prov FROM store_state) WHERE rowid = NEW.rowid;
END;
CREATE TRIGGER threads_rewritten AFTER UPDATE OF project, record ON threads BEGIN
    UPDATE store_state SET seq = seq + 1;
    UPDATE threads SET seq = (SELECT seq FROM store_state), prov = (SELECT prov FROM store_state) WHERE rowid = NEW.rowid;
END;
CREATE TRIGGER threads_removed AFTER DELETE ON threads BEGIN
    UPDATE store_state SET seq = seq + 1;
    INSERT INTO removals (tbl, k1, seq, prov) SELECT 'threads', OLD.id, seq, prov FROM store_state;
END;

CREATE TRIGGER thread_meta_written AFTER INSERT ON thread_meta BEGIN
    UPDATE store_state SET seq = seq + 1;
    UPDATE thread_meta SET seq = (SELECT seq FROM store_state), prov = (SELECT prov FROM store_state) WHERE rowid = NEW.rowid;
END;
CREATE TRIGGER thread_meta_rewritten AFTER UPDATE OF record ON thread_meta BEGIN
    UPDATE store_state SET seq = seq + 1;
    UPDATE thread_meta SET seq = (SELECT seq FROM store_state), prov = (SELECT prov FROM store_state) WHERE rowid = NEW.rowid;
END;
CREATE TRIGGER thread_meta_removed AFTER DELETE ON thread_meta BEGIN
    UPDATE store_state SET seq = seq + 1;
    INSERT INTO removals (tbl, k1, seq, prov) SELECT 'thread_meta', OLD.id, seq, prov FROM store_state;
END;

CREATE TRIGGER excerpts_written AFTER INSERT ON excerpts BEGIN
    UPDATE store_state SET seq = seq + 1;
    UPDATE excerpts SET seq = (SELECT seq FROM store_state), prov = (SELECT prov FROM store_state) WHERE rowid = NEW.rowid;
END;
CREATE TRIGGER excerpts_rewritten AFTER UPDATE OF text ON excerpts BEGIN
    UPDATE store_state SET seq = seq + 1;
    UPDATE excerpts SET seq = (SELECT seq FROM store_state), prov = (SELECT prov FROM store_state) WHERE rowid = NEW.rowid;
END;
CREATE TRIGGER excerpts_removed AFTER DELETE ON excerpts BEGIN
    UPDATE store_state SET seq = seq + 1;
    INSERT INTO removals (tbl, k1, k2, seq, prov) SELECT 'excerpts', OLD.thread_id, OLD.turn, seq, prov FROM store_state;
END;

CREATE TRIGGER projects_written AFTER INSERT ON projects BEGIN
    UPDATE store_state SET seq = seq + 1;
    UPDATE projects SET seq = (SELECT seq FROM store_state), prov = (SELECT prov FROM store_state) WHERE rowid = NEW.rowid;
END;
CREATE TRIGGER projects_rewritten AFTER UPDATE OF root_path, record ON projects BEGIN
    UPDATE store_state SET seq = seq + 1;
    UPDATE projects SET seq = (SELECT seq FROM store_state), prov = (SELECT prov FROM store_state) WHERE rowid = NEW.rowid;
END;
CREATE TRIGGER projects_removed AFTER DELETE ON projects BEGIN
    UPDATE store_state SET seq = seq + 1;
    INSERT INTO removals (tbl, k1, seq, prov) SELECT 'projects', OLD.id, seq, prov FROM store_state;
END;

CREATE TRIGGER archive_entries_written AFTER INSERT ON archive_entries BEGIN
    UPDATE store_state SET seq = seq + 1;
    UPDATE archive_entries SET seq = (SELECT seq FROM store_state), prov = (SELECT prov FROM store_state) WHERE rowid = NEW.rowid;
END;
CREATE TRIGGER archive_entries_rewritten AFTER UPDATE OF hash, record, threads_hid, thread_meta_hid, excerpts_hid ON archive_entries BEGIN
    UPDATE store_state SET seq = seq + 1;
    UPDATE archive_entries SET seq = (SELECT seq FROM store_state), prov = (SELECT prov FROM store_state) WHERE rowid = NEW.rowid;
END;
CREATE TRIGGER archive_entries_removed AFTER DELETE ON archive_entries BEGIN
    UPDATE store_state SET seq = seq + 1;
    INSERT INTO removals (tbl, k1, seq, prov) SELECT 'archive_entries', OLD.thr_id, seq, prov FROM store_state;
END;

CREATE TRIGGER symbols_written AFTER INSERT ON symbols BEGIN
    UPDATE store_state SET seq = seq + 1;
    UPDATE symbols SET seq = (SELECT seq FROM store_state), prov = (SELECT prov FROM store_state) WHERE rowid = NEW.rowid;
END;
CREATE TRIGGER symbols_rewritten AFTER UPDATE OF record ON symbols BEGIN
    UPDATE store_state SET seq = seq + 1;
    UPDATE symbols SET seq = (SELECT seq FROM store_state), prov = (SELECT prov FROM store_state) WHERE rowid = NEW.rowid;
END;
CREATE TRIGGER symbols_removed AFTER DELETE ON symbols BEGIN
    UPDATE store_state SET seq = seq + 1;
    INSERT INTO removals (tbl, k1, seq, prov) SELECT 'symbols', OLD.symbol, seq, prov FROM store_state;
END;

CREATE TRIGGER digests_written AFTER INSERT ON digests BEGIN
    UPDATE store_state SET seq = seq + 1;
    UPDATE digests SET seq = (SELECT seq FROM store_state), prov = (SELECT prov FROM store_state) WHERE rowid = NEW.rowid;
END;
CREATE TRIGGER digests_rewritten AFTER UPDATE OF record ON digests BEGIN
    UPDATE store_state SET seq = seq + 1;
    UPDATE digests SET seq = (SELECT seq FROM store_state), prov = (SELECT prov FROM store_state) WHERE rowid = NEW.rowid;
END;
CREATE TRIGGER digests_removed AFTER DELETE ON digests BEGIN
    UPDATE store_state SET seq = seq + 1;
    INSERT INTO removals (tbl, k1, seq, prov) SELECT 'digests', OLD.project, seq, prov FROM store_state;
END;

-- ---------- history (insert-only) ----------
--
-- Each row carries the day it was sealed in and its writer. A tombstone
-- row marks its key removed as of that seal. The store as it stood at day
-- N is, per key, the latest row at or before N.

CREATE TABLE threads_history (
    hid       INTEGER PRIMARY KEY AUTOINCREMENT,
    day       INTEGER NOT NULL,
    prov      TEXT NOT NULL,
    tombstone INTEGER NOT NULL DEFAULT 0,
    id        TEXT NOT NULL,
    project   TEXT,
    record    TEXT
);
CREATE INDEX threads_history_key ON threads_history (id);

CREATE TABLE thread_meta_history (
    hid       INTEGER PRIMARY KEY AUTOINCREMENT,
    day       INTEGER NOT NULL,
    prov      TEXT NOT NULL,
    tombstone INTEGER NOT NULL DEFAULT 0,
    id        TEXT NOT NULL,
    record    TEXT
);
CREATE INDEX thread_meta_history_key ON thread_meta_history (id);

CREATE TABLE excerpts_history (
    hid       INTEGER PRIMARY KEY AUTOINCREMENT,
    day       INTEGER NOT NULL,
    prov      TEXT NOT NULL,
    tombstone INTEGER NOT NULL DEFAULT 0,
    thread_id TEXT NOT NULL,
    turn      INTEGER NOT NULL,
    text      TEXT
);
CREATE INDEX excerpts_history_key ON excerpts_history (thread_id, turn);

CREATE TABLE projects_history (
    hid       INTEGER PRIMARY KEY AUTOINCREMENT,
    day       INTEGER NOT NULL,
    prov      TEXT NOT NULL,
    tombstone INTEGER NOT NULL DEFAULT 0,
    id        TEXT NOT NULL,
    root_path TEXT,
    record    TEXT
);
CREATE INDEX projects_history_key ON projects_history (id);

CREATE TABLE archive_entries_history (
    hid       INTEGER PRIMARY KEY AUTOINCREMENT,
    day       INTEGER NOT NULL,
    prov      TEXT NOT NULL,
    tombstone INTEGER NOT NULL DEFAULT 0,
    thr_id          TEXT NOT NULL,
    hash            TEXT,
    record          TEXT,
    threads_hid     INTEGER,
    thread_meta_hid INTEGER,
    excerpts_hid    INTEGER
);
CREATE INDEX archive_entries_history_key ON archive_entries_history (thr_id);

CREATE TABLE symbols_history (
    hid       INTEGER PRIMARY KEY AUTOINCREMENT,
    day       INTEGER NOT NULL,
    prov      TEXT NOT NULL,
    tombstone INTEGER NOT NULL DEFAULT 0,
    symbol    TEXT NOT NULL,
    record    TEXT
);
CREATE INDEX symbols_history_key ON symbols_history (symbol);

CREATE TABLE digests_history (
    hid       INTEGER PRIMARY KEY AUTOINCREMENT,
    day       INTEGER NOT NULL,
    prov      TEXT NOT NULL,
    tombstone INTEGER NOT NULL DEFAULT 0,
    project   TEXT NOT NULL,
    record    TEXT
);
CREATE INDEX digests_history_key ON digests_history (project);

-- Directive files stay files; each seal copies the bytes of every one that
-- differs from its latest row here, and writes a tombstone row, content
-- NULL, for each path whose file is gone. path is relative to directives/.
CREATE TABLE directive_history (
    hid       INTEGER PRIMARY KEY AUTOINCREMENT,
    day       INTEGER NOT NULL,
    prov      TEXT NOT NULL,
    tombstone INTEGER NOT NULL DEFAULT 0,
    path      TEXT NOT NULL,
    content   BLOB
);
CREATE INDEX directive_history_key ON directive_history (path);

-- The sealed days: one row per day, with the write sequence its seal
-- reached.
CREATE TABLE days (
    day INTEGER PRIMARY KEY,
    seq INTEGER NOT NULL
);

-- Life events the seals derive from the history rows they write.
CREATE TABLE lifecycle_events (
    kind  TEXT NOT NULL,
    id    TEXT NOT NULL,
    event TEXT NOT NULL,
    at    TEXT NOT NULL,
    day   INTEGER NOT NULL, -- the day sealed when it was recorded
    PRIMARY KEY (kind, id, event)
);

CREATE TRIGGER threads_history_insert_only_update BEFORE UPDATE ON threads_history BEGIN SELECT RAISE(ABORT, 'threads_history is insert-only'); END;
CREATE TRIGGER threads_history_insert_only_delete BEFORE DELETE ON threads_history BEGIN SELECT RAISE(ABORT, 'threads_history is insert-only'); END;
CREATE TRIGGER thread_meta_history_insert_only_update BEFORE UPDATE ON thread_meta_history BEGIN SELECT RAISE(ABORT, 'thread_meta_history is insert-only'); END;
CREATE TRIGGER thread_meta_history_insert_only_delete BEFORE DELETE ON thread_meta_history BEGIN SELECT RAISE(ABORT, 'thread_meta_history is insert-only'); END;
CREATE TRIGGER excerpts_history_insert_only_update BEFORE UPDATE ON excerpts_history BEGIN SELECT RAISE(ABORT, 'excerpts_history is insert-only'); END;
CREATE TRIGGER excerpts_history_insert_only_delete BEFORE DELETE ON excerpts_history BEGIN SELECT RAISE(ABORT, 'excerpts_history is insert-only'); END;
CREATE TRIGGER projects_history_insert_only_update BEFORE UPDATE ON projects_history BEGIN SELECT RAISE(ABORT, 'projects_history is insert-only'); END;
CREATE TRIGGER projects_history_insert_only_delete BEFORE DELETE ON projects_history BEGIN SELECT RAISE(ABORT, 'projects_history is insert-only'); END;
CREATE TRIGGER archive_entries_history_insert_only_update BEFORE UPDATE ON archive_entries_history BEGIN SELECT RAISE(ABORT, 'archive_entries_history is insert-only'); END;
CREATE TRIGGER archive_entries_history_insert_only_delete BEFORE DELETE ON archive_entries_history BEGIN SELECT RAISE(ABORT, 'archive_entries_history is insert-only'); END;
CREATE TRIGGER symbols_history_insert_only_update BEFORE UPDATE ON symbols_history BEGIN SELECT RAISE(ABORT, 'symbols_history is insert-only'); END;
CREATE TRIGGER symbols_history_insert_only_delete BEFORE DELETE ON symbols_history BEGIN SELECT RAISE(ABORT, 'symbols_history is insert-only'); END;
CREATE TRIGGER digests_history_insert_only_update BEFORE UPDATE ON digests_history BEGIN SELECT RAISE(ABORT, 'digests_history is insert-only'); END;
CREATE TRIGGER digests_history_insert_only_delete BEFORE DELETE ON digests_history BEGIN SELECT RAISE(ABORT, 'digests_history is insert-only'); END;
CREATE TRIGGER directive_history_insert_only_update BEFORE UPDATE ON directive_history BEGIN SELECT RAISE(ABORT, 'directive_history is insert-only'); END;
CREATE TRIGGER directive_history_insert_only_delete BEFORE DELETE ON directive_history BEGIN SELECT RAISE(ABORT, 'directive_history is insert-only'); END;
CREATE TRIGGER days_insert_only_update BEFORE UPDATE ON days BEGIN SELECT RAISE(ABORT, 'days is insert-only'); END;
CREATE TRIGGER days_insert_only_delete BEFORE DELETE ON days BEGIN SELECT RAISE(ABORT, 'days is insert-only'); END;
CREATE TRIGGER lifecycle_events_insert_only_update BEFORE UPDATE ON lifecycle_events BEGIN SELECT RAISE(ABORT, 'lifecycle_events is insert-only'); END;
CREATE TRIGGER lifecycle_events_insert_only_delete BEFORE DELETE ON lifecycle_events BEGIN SELECT RAISE(ABORT, 'lifecycle_events is insert-only'); END;
