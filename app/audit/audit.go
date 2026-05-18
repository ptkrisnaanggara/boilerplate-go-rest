package audit

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"boilerplate-go-rest/app/logger"

	"gorm.io/gorm"
)

// Action represents the type of audit action
type Action string

const (
	ActionCreate Action = "create"
	ActionUpdate Action = "update"
	ActionDelete Action = "delete"
)

// AuditLog represents an audit log entry
type AuditLog struct {
	ID         uint            `gorm:"primarykey" json:"id"`
	UserID     uint            `gorm:"index" json:"user_id"`
	UserUID    string          `gorm:"type:varchar(255);index" json:"user_uid"`
	Action     Action          `gorm:"type:varchar(20);index" json:"action"`
	EntityType string          `gorm:"type:varchar(100);index" json:"entity_type"`
	EntityID   uint            `gorm:"index" json:"entity_id"`
	OldValues  json.RawMessage `gorm:"type:jsonb" json:"old_values,omitempty"`
	NewValues  json.RawMessage `gorm:"type:jsonb" json:"new_values,omitempty"`
	IPAddress  string          `gorm:"type:varchar(45)" json:"ip_address,omitempty"`
	UserAgent  string          `gorm:"type:varchar(500)" json:"user_agent,omitempty"`
	RequestID  string          `gorm:"type:varchar(100);index" json:"request_id,omitempty"`
	CreatedAt  time.Time       `gorm:"autoCreateTime" json:"created_at"`
}

// TableName overrides the table name
func (AuditLog) TableName() string {
	return "audit_logs"
}

// Logger provides audit logging functionality
type Logger struct {
	db *gorm.DB
}

// NewLogger creates a new audit logger
func NewLogger(db *gorm.DB) *Logger {
	return &Logger{db: db}
}

// Log creates an audit log entry
func (l *Logger) Log(ctx context.Context, entry LogEntry) error {
	auditLog := AuditLog{
		UserID:     entry.UserID,
		UserUID:    entry.UserUID,
		Action:     entry.Action,
		EntityType: entry.EntityType,
		EntityID:   entry.EntityID,
		IPAddress:  entry.IPAddress,
		UserAgent:  entry.UserAgent,
	}

	// Extract request ID from context
	if reqID, ok := ctx.Value(logger.RequestIDKey).(string); ok {
		auditLog.RequestID = reqID
	}

	if entry.OldValues != nil {
		data, err := json.Marshal(entry.OldValues)
		if err == nil {
			auditLog.OldValues = data
		}
	}

	if entry.NewValues != nil {
		data, err := json.Marshal(entry.NewValues)
		if err == nil {
			auditLog.NewValues = data
		}
	}

	result := l.db.WithContext(ctx).Create(&auditLog)
	if result.Error != nil {
		slog.Error("Failed to create audit log",
			slog.String("action", string(entry.Action)),
			slog.String("entity_type", entry.EntityType),
			slog.Uint64("entity_id", uint64(entry.EntityID)),
			slog.String("error", result.Error.Error()),
		)
		return result.Error
	}

	return nil
}

// LogAsync creates an audit log entry asynchronously (fire-and-forget)
func (l *Logger) LogAsync(ctx context.Context, entry LogEntry) {
	go func() {
		if err := l.Log(context.Background(), entry); err != nil {
			slog.Error("Async audit log failed", slog.String("error", err.Error()))
		}
	}()
}

// LogEntry is the input for creating an audit log
type LogEntry struct {
	UserID     uint
	UserUID    string
	Action     Action
	EntityType string
	EntityID   uint
	OldValues  interface{}
	NewValues  interface{}
	IPAddress  string
	UserAgent  string
}

// ==============================
// GORM Plugin (auto-audit)
// ==============================

// Plugin is a GORM plugin that automatically creates audit logs
type Plugin struct {
	logger *Logger
}

// NewPlugin creates a new audit GORM plugin
func NewPlugin(db *gorm.DB) *Plugin {
	return &Plugin{
		logger: NewLogger(db),
	}
}

// Name returns the plugin name
func (p *Plugin) Name() string {
	return "audit"
}

// Initialize registers GORM callbacks for auditing
func (p *Plugin) Initialize(db *gorm.DB) error {
	// After Create
	db.Callback().Create().After("gorm:create").Register("audit:after_create", func(tx *gorm.DB) {
		if tx.Error != nil || tx.Statement == nil {
			return
		}
		p.logFromCallback(tx, ActionCreate)
	})

	// After Update
	db.Callback().Update().After("gorm:update").Register("audit:after_update", func(tx *gorm.DB) {
		if tx.Error != nil || tx.Statement == nil {
			return
		}
		p.logFromCallback(tx, ActionUpdate)
	})

	// After Delete
	db.Callback().Delete().After("gorm:delete").Register("audit:after_delete", func(tx *gorm.DB) {
		if tx.Error != nil || tx.Statement == nil {
			return
		}
		p.logFromCallback(tx, ActionDelete)
	})

	return nil
}

func (p *Plugin) logFromCallback(tx *gorm.DB, action Action) {
	ctx := tx.Statement.Context
	if ctx == nil {
		ctx = context.Background()
	}

	// Skip audit log table itself to prevent infinite loop
	if tx.Statement.Table == "audit_logs" {
		return
	}

	entry := LogEntry{
		Action:     action,
		EntityType: tx.Statement.Table,
		NewValues:  tx.Statement.Dest,
	}

	// Try to extract user info from context
	if userID, ok := ctx.Value(logger.UserIDKey).(uint); ok {
		entry.UserID = userID
	}

	p.logger.LogAsync(ctx, entry)
}
