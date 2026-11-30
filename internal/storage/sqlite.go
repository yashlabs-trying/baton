// Package storage persists conservative agent session metadata. Raw prompts
// and tool arguments are never stored by default: only hashes, counts, and
// classifications.
package storage

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

type TurnRecord struct {
	SessionID        string
	Tenant           string
	RequestID        string
	Model            string
	PromptTokens     int
	CompletionTokens int
	FinishReason     string
	ToolCalls        int
	Repaired         bool
	Recovery         string
	FailureCode      string
	LatencyMS        int64
	PromptHash       string
	InferredSession  bool
	ToolCallHashes   []ToolCallRecord
}

type ToolCallRecord struct {
	Name       string
	ArgsSHA256 string
	Valid      bool
	Repaired   bool
}

type Signal struct {
	Kind   string `json:"kind"`
	Detail string `json:"detail"`
	Count  int    `json:"count"`
}

func Open(path string) (*Store, error) {
	if path == "" {
		path = ":memory:"
	} else if !strings.HasPrefix(path, "file:") && path != ":memory:" {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return nil, fmt.Errorf("session store dir: %w", err)
		}
	}
	dsn := path
	if path != ":memory:" && !strings.HasPrefix(path, "file:") {
		dsn = "file:" + path
	}
	db, err := sql.Open("sqlite", dsn+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(4)
	db.SetConnMaxLifetime(time.Hour)
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) migrate() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS sessions (
			id TEXT PRIMARY KEY,
			tenant TEXT NOT NULL,
			inferred INTEGER NOT NULL DEFAULT 0,
			created_at INTEGER NOT NULL,
			updated_at INTEGER NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS turns (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			session_id TEXT NOT NULL,
			tenant TEXT NOT NULL,
			request_id TEXT,
			model TEXT,
			prompt_tokens INTEGER,
			completion_tokens INTEGER,
			finish_reason TEXT,
			tool_calls INTEGER,
			repaired INTEGER,
			recovery TEXT,
			latency_ms INTEGER,
			prompt_hash TEXT,
			created_at INTEGER NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS turns_session ON turns(session_id, created_at)`,
		`CREATE TABLE IF NOT EXISTS tool_calls (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			session_id TEXT NOT NULL,
			turn_id INTEGER NOT NULL,
			name TEXT NOT NULL,
			args_sha256 TEXT NOT NULL,
			valid INTEGER NOT NULL,
			repaired INTEGER NOT NULL,
			created_at INTEGER NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS tool_calls_sig ON tool_calls(session_id, name, args_sha256, created_at)`,
		`CREATE TABLE IF NOT EXISTS signals (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			session_id TEXT NOT NULL,
			kind TEXT NOT NULL,
			detail TEXT,
			created_at INTEGER NOT NULL
		)`,
	}
	for _, q := range stmts {
		if _, err := s.db.Exec(q); err != nil {
			return fmt.Errorf("migrate: %w", err)
		}
	}
	if err := s.ensureColumn("turns", "failure_code", "TEXT"); err != nil {
		return err
	}
	return nil
}

func (s *Store) ensureColumn(table, column, typ string) error {
	rows, err := s.db.Query(`PRAGMA table_info(` + table + `)`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt any
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			return err
		}
		if name == column {
			return nil
		}
	}
	_, err = s.db.Exec(`ALTER TABLE ` + table + ` ADD COLUMN ` + column + ` ` + typ)
	return err
}

func (s *Store) Close() error { return s.db.Close() }

// RecordTurn persists a turn and returns observational signals. It never
// suppresses or rewrites agent behavior.
func (s *Store) RecordTurn(ctx context.Context, r TurnRecord) ([]Signal, error) {
	if strings.TrimSpace(r.SessionID) == "" {
		return nil, nil
	}
	now := time.Now().Unix()
	inferred := 0
	if r.InferredSession {
		inferred = 1
	}
	if _, err := s.db.ExecContext(ctx,
		`INSERT INTO sessions(id,tenant,inferred,created_at,updated_at) VALUES(?,?,?,?,?)
		 ON CONFLICT(id) DO UPDATE SET updated_at=excluded.updated_at`,
		r.SessionID, r.Tenant, inferred, now, now); err != nil {
		return nil, err
	}
	repaired := 0
	if r.Repaired {
		repaired = 1
	}
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO turns(session_id,tenant,request_id,model,prompt_tokens,completion_tokens,finish_reason,tool_calls,repaired,recovery,failure_code,latency_ms,prompt_hash,created_at)
		 VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		r.SessionID, r.Tenant, r.RequestID, r.Model, r.PromptTokens, r.CompletionTokens,
		r.FinishReason, r.ToolCalls, repaired, r.Recovery, r.FailureCode, r.LatencyMS, r.PromptHash, now)
	if err != nil {
		return nil, err
	}
	turnID, _ := res.LastInsertId()
	var signals []Signal
	for _, tc := range r.ToolCallHashes {
		v := 0
		if tc.Valid {
			v = 1
		}
		rp := 0
		if tc.Repaired {
			rp = 1
		}
		if _, err := s.db.ExecContext(ctx,
			`INSERT INTO tool_calls(session_id,turn_id,name,args_sha256,valid,repaired,created_at) VALUES(?,?,?,?,?,?,?)`,
			r.SessionID, turnID, tc.Name, tc.ArgsSHA256, v, rp, now); err != nil {
			return nil, err
		}
		var count int
		if err := s.db.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM tool_calls WHERE session_id=? AND name=? AND args_sha256=?`,
			r.SessionID, tc.Name, tc.ArgsSHA256).Scan(&count); err != nil {
			return nil, err
		}
		if count >= 3 {
			sig := Signal{Kind: "repeated_tool_call", Detail: "identical tool call observed " + fmt.Sprint(count) + " times", Count: count}
			signals = append(signals, sig)
			if _, err := s.db.ExecContext(ctx,
				`INSERT INTO signals(session_id,kind,detail,created_at) VALUES(?,?,?,?)`,
				r.SessionID, sig.Kind, sig.Detail, now); err != nil {
				return nil, err
			}
		}
	}
	return signals, nil
}

// SignalCount returns how many signals of a kind were recorded for a session.
func (s *Store) SignalCount(ctx context.Context, sessionID, kind string) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM signals WHERE session_id=? AND kind=?", sessionID, kind).Scan(&n)
	return n, err
}
