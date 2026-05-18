-- +++ UP Migration
CREATE TABLE audit_logs (
	id BIGSERIAL PRIMARY KEY,
	user_id BIGINT NOT NULL DEFAULT 0,
	user_uid VARCHAR(255) NOT NULL DEFAULT '',
	action VARCHAR(20) NOT NULL,
	entity_type VARCHAR(100) NOT NULL,
	entity_id BIGINT NOT NULL DEFAULT 0,
	old_values JSONB NULL,
	new_values JSONB NULL,
	ip_address VARCHAR(45) NULL,
	user_agent VARCHAR(500) NULL,
	request_id VARCHAR(100) NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_audit_logs_user_id ON audit_logs(user_id);
CREATE INDEX idx_audit_logs_user_uid ON audit_logs(user_uid);
CREATE INDEX idx_audit_logs_action ON audit_logs(action);
CREATE INDEX idx_audit_logs_entity_type ON audit_logs(entity_type);
CREATE INDEX idx_audit_logs_entity_id ON audit_logs(entity_id);
CREATE INDEX idx_audit_logs_request_id ON audit_logs(request_id);
CREATE INDEX idx_audit_logs_created_at ON audit_logs(created_at);
-- --- DOWN Migration
DROP TABLE IF EXISTS audit_logs;
