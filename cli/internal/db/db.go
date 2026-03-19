package db

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/vibeguard/cli/internal/collector"

	_ "modernc.org/sqlite"
)

// Store manages local SQLite persistence for telemetry events.
type Store struct {
	db *sql.DB
}

// LogEntry represents a row from the events table for display.
type LogEntry struct {
	ID        int64
	Timestamp time.Time
	Type      string
	Content   string
	ToolName  string
	TokensIn  int64
	TokensOut int64
	CostUSD   float64
	SessionID string
}

// Open creates or opens the SQLite database at ~/.vibe/history.db.
func Open() (*Store, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("get home dir: %w", err)
	}

	dir := filepath.Join(home, ".vibe")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create .vibe dir: %w", err)
	}

	dbPath := filepath.Join(dir, "history.db")
	database, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	// Performance pragmas for minimal write latency
	pragmas := []string{
		"PRAGMA journal_mode=WAL",
		"PRAGMA synchronous=NORMAL",
		"PRAGMA cache_size=10000",
		"PRAGMA busy_timeout=5000",
	}
	for _, p := range pragmas {
		if _, err := database.Exec(p); err != nil {
			database.Close()
			return nil, fmt.Errorf("exec pragma %q: %w", p, err)
		}
	}

	if err := migrate(database); err != nil {
		database.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}

	return &Store{db: database}, nil
}

func migrate(database *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS sessions (
		id TEXT PRIMARY KEY,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		total_cost_usd REAL DEFAULT 0
	);

	CREATE TABLE IF NOT EXISTS events (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		session_id TEXT NOT NULL DEFAULT '',
		timestamp DATETIME NOT NULL,
		type TEXT NOT NULL,
		content TEXT,
		tool_name TEXT,
		tool_args TEXT,
		tokens_in INTEGER DEFAULT 0,
		tokens_out INTEGER DEFAULT 0,
		cost_usd REAL DEFAULT 0,
		metadata TEXT,
		synced INTEGER DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_events_session ON events(session_id);
	CREATE INDEX IF NOT EXISTS idx_events_timestamp ON events(timestamp);
	CREATE INDEX IF NOT EXISTS idx_events_synced ON events(synced);
	`
	_, err := database.Exec(schema)
	return err
}

// InsertEvent stores a telemetry event in the local database.
func (s *Store) InsertEvent(evt collector.Event) error {
	metaJSON, err := json.Marshal(evt.Metadata)
	if err != nil {
		metaJSON = []byte("{}")
	}

	_, err = s.db.Exec(`
		INSERT INTO events (session_id, timestamp, type, content, tool_name, tool_args, tokens_in, tokens_out, cost_usd, metadata)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		evt.SessionID,
		evt.Timestamp.UTC().Format(time.RFC3339Nano),
		evt.Type,
		evt.Content,
		evt.ToolName,
		evt.ToolArgs,
		evt.TokensIn,
		evt.TokensOut,
		evt.CostUSD,
		string(metaJSON),
	)
	return err
}

// EnsureSession creates a session record if it doesn't exist.
func (s *Store) EnsureSession(sessionID string) error {
	_, err := s.db.Exec(`INSERT OR IGNORE INTO sessions (id) VALUES (?)`, sessionID)
	return err
}

// RecentLogs returns the last N log entries ordered by timestamp desc.
func (s *Store) RecentLogs(limit int) ([]LogEntry, error) {
	rows, err := s.db.Query(`
		SELECT id, timestamp, type, content, tool_name, tokens_in, tokens_out, cost_usd, session_id
		FROM events
		ORDER BY timestamp DESC
		LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []LogEntry
	for rows.Next() {
		var e LogEntry
		var ts string
		if err := rows.Scan(&e.ID, &ts, &e.Type, &e.Content, &e.ToolName, &e.TokensIn, &e.TokensOut, &e.CostUSD, &e.SessionID); err != nil {
			return nil, err
		}
		e.Timestamp, _ = time.Parse(time.RFC3339Nano, ts)
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

// UnsyncedEvents returns events not yet forwarded to the cloud.
func (s *Store) UnsyncedEvents(limit int) ([]LogEntry, error) {
	rows, err := s.db.Query(`
		SELECT id, timestamp, type, content, tool_name, tokens_in, tokens_out, cost_usd, session_id
		FROM events
		WHERE synced = 0
		ORDER BY timestamp ASC
		LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []LogEntry
	for rows.Next() {
		var e LogEntry
		var ts string
		if err := rows.Scan(&e.ID, &ts, &e.Type, &e.Content, &e.ToolName, &e.TokensIn, &e.TokensOut, &e.CostUSD, &e.SessionID); err != nil {
			return nil, err
		}
		e.Timestamp, _ = time.Parse(time.RFC3339Nano, ts)
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

// MarkSynced marks a batch of events as synced by their IDs.
func (s *Store) MarkSynced(ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	stmt, err := tx.Prepare("UPDATE events SET synced = 1 WHERE id = ?")
	if err != nil {
		tx.Rollback()
		return err
	}
	defer stmt.Close()

	for _, id := range ids {
		if _, err := stmt.Exec(id); err != nil {
			tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

// SessionCost returns the total cost for a given session.
func (s *Store) SessionCost(sessionID string) (float64, error) {
	var cost float64
	err := s.db.QueryRow(`SELECT COALESCE(SUM(cost_usd), 0) FROM events WHERE session_id = ?`, sessionID).Scan(&cost)
	return cost, err
}

// TotalCost returns the total cost across all sessions.
func (s *Store) TotalCost() (float64, error) {
	var cost float64
	err := s.db.QueryRow(`SELECT COALESCE(SUM(cost_usd), 0) FROM events`).Scan(&cost)
	return cost, err
}

// Close closes the database connection.
func (s *Store) Close() error {
	return s.db.Close()
}
