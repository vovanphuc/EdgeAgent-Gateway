package safety

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/edgeagent/gateway/internal/domain"
)

// AuditLog is an append-only execution log backed by SQLite.
type AuditLog struct {
	db       *sql.DB
	mu       sync.Mutex
	lastHash string
}

// NewAuditLog opens or creates the audit log database.
func NewAuditLog(dbPath string) (*AuditLog, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open audit db: %w", err)
	}

	if err := createSchema(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("create audit schema: %w", err)
	}

	al := &AuditLog{db: db}

	// Load last hash for chain continuity
	var lastHash sql.NullString
	err = db.QueryRow("SELECT audit_hash FROM execution_log ORDER BY created_at DESC LIMIT 1").Scan(&lastHash)
	if err == nil && lastHash.Valid {
		al.lastHash = lastHash.String
	}

	slog.Info("audit log initialized", "path", dbPath)
	return al, nil
}

func createSchema(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS execution_log (
		id              TEXT PRIMARY KEY,
		action_id       TEXT NOT NULL,
		tool_name       TEXT NOT NULL,
		device_id       TEXT NOT NULL,
		params          TEXT NOT NULL,
		result          TEXT,
		error           TEXT,
		duration_ms     INTEGER,
		caller_identity TEXT NOT NULL,
		caller_role     TEXT NOT NULL,
		caller_source   TEXT NOT NULL,
		approval_id     TEXT,
		policy_rule_id  TEXT,
		policy_effect   TEXT NOT NULL,
		audit_hash      TEXT NOT NULL,
		created_at      TEXT NOT NULL
	);
	CREATE INDEX IF NOT EXISTS idx_execution_log_tool ON execution_log(tool_name);
	CREATE INDEX IF NOT EXISTS idx_execution_log_device ON execution_log(device_id);
	CREATE INDEX IF NOT EXISTS idx_execution_log_caller ON execution_log(caller_identity);
	CREATE INDEX IF NOT EXISTS idx_execution_log_created ON execution_log(created_at);
	`
	_, err := db.Exec(schema)
	return err
}

// Record appends an execution record to the audit log.
func (al *AuditLog) Record(action *domain.Action, result json.RawMessage, execErr error, policyEffect domain.Effect, ruleID string, durationMs int64, approvalID string) error {
	al.mu.Lock()
	defer al.mu.Unlock()

	record := &domain.ExecutionRecord{
		ID:           uuid.New().String(),
		ActionID:     action.ID,
		ToolName:     action.ToolName,
		DeviceID:     action.DeviceID,
		Params:       action.Params,
		Result:       result,
		DurationMs:   durationMs,
		Caller:       action.Caller,
		ApprovalID:   approvalID,
		PolicyRuleID: ruleID,
		PolicyEffect: string(policyEffect),
		CreatedAt:    time.Now(),
	}

	if execErr != nil {
		record.Error = execErr.Error()
	}

	record.AuditHash = al.computeHash(record)
	al.lastHash = record.AuditHash

	return al.insert(record)
}

func (al *AuditLog) computeHash(record *domain.ExecutionRecord) string {
	data := fmt.Sprintf("%s|%s|%s|%s|%s|%s",
		al.lastHash, record.ID, record.ToolName, record.DeviceID,
		string(record.Params), record.CreatedAt.Format(time.RFC3339Nano))
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:])
}

func (al *AuditLog) insert(r *domain.ExecutionRecord) error {
	_, err := al.db.Exec(`
		INSERT INTO execution_log (
			id, action_id, tool_name, device_id, params, result, error,
			duration_ms, caller_identity, caller_role, caller_source,
			approval_id, policy_rule_id, policy_effect, audit_hash, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		r.ID, r.ActionID, r.ToolName, r.DeviceID,
		string(r.Params), string(r.Result), r.Error,
		r.DurationMs, r.Caller.Identity, r.Caller.Role, r.Caller.Source,
		r.ApprovalID, r.PolicyRuleID, r.PolicyEffect, r.AuditHash,
		r.CreatedAt.Format(time.RFC3339Nano),
	)
	return err
}

// QueryOpts specifies audit log query filters.
type QueryOpts struct {
	ToolName string
	DeviceID string
	Caller   string
	Since    *time.Time
	Until    *time.Time
	Limit    int
}

// Query returns execution records matching the given filters.
func (al *AuditLog) Query(opts QueryOpts) ([]domain.ExecutionRecord, error) {
	query := "SELECT id, action_id, tool_name, device_id, params, result, error, duration_ms, caller_identity, caller_role, caller_source, approval_id, policy_rule_id, policy_effect, audit_hash, created_at FROM execution_log WHERE 1=1"
	var args []interface{}

	if opts.ToolName != "" {
		query += " AND tool_name = ?"
		args = append(args, opts.ToolName)
	}
	if opts.DeviceID != "" {
		query += " AND device_id = ?"
		args = append(args, opts.DeviceID)
	}
	if opts.Caller != "" {
		query += " AND caller_identity = ?"
		args = append(args, opts.Caller)
	}
	if opts.Since != nil {
		query += " AND created_at >= ?"
		args = append(args, opts.Since.Format(time.RFC3339Nano))
	}
	if opts.Until != nil {
		query += " AND created_at <= ?"
		args = append(args, opts.Until.Format(time.RFC3339Nano))
	}

	query += " ORDER BY created_at DESC"

	limit := opts.Limit
	if limit <= 0 {
		limit = 100
	}
	query += " LIMIT ?"
	args = append(args, limit)

	rows, err := al.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []domain.ExecutionRecord
	for rows.Next() {
		var r domain.ExecutionRecord
		var params, result, createdAt string
		var errStr sql.NullString

		err := rows.Scan(
			&r.ID, &r.ActionID, &r.ToolName, &r.DeviceID,
			&params, &result, &errStr, &r.DurationMs,
			&r.Caller.Identity, &r.Caller.Role, &r.Caller.Source,
			&r.ApprovalID, &r.PolicyRuleID, &r.PolicyEffect,
			&r.AuditHash, &createdAt,
		)
		if err != nil {
			return nil, err
		}

		r.Params = json.RawMessage(params)
		r.Result = json.RawMessage(result)
		if errStr.Valid {
			r.Error = errStr.String
		}
		r.CreatedAt, _ = time.Parse(time.RFC3339Nano, createdAt)

		records = append(records, r)
	}

	return records, rows.Err()
}

// Close closes the audit log database.
func (al *AuditLog) Close() error {
	return al.db.Close()
}
