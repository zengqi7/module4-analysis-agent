package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"module4-analysis-agent/internal/config"
)

type SchemaStore struct {
	db  *sql.DB
	cfg config.Config
}

func NewSchemaStore(db *sql.DB, cfg config.Config) *SchemaStore {
	return &SchemaStore{db: db, cfg: cfg}
}

func (s *SchemaStore) EnsureBaseSchema(ctx context.Context) error {
	for _, stmt := range module3CoreSchemaStatements {
		if _, err := s.db.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("exec module3 schema statement: %w", err)
		}
	}
	for _, stmt := range baseSchemaStatements {
		if _, err := s.db.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("exec schema statement: %w", err)
		}
	}
	for _, migration := range baseSchemaMigrations {
		if err := s.ensureColumn(ctx, migration); err != nil {
			return fmt.Errorf("exec schema migration: %w", err)
		}
	}
	return nil
}

func (s *SchemaStore) EnsureAnalysisView(ctx context.Context) (bool, error) {
	if strings.ToLower(s.cfg.Analysis.SchemaMode) != "view" {
		return false, nil
	}
	exists, err := s.viewExists(ctx, s.cfg.Analysis.ViewName)
	if err != nil {
		return false, fmt.Errorf("check view exists: %w", err)
	}
	if exists {
		return true, nil
	}
	if !s.cfg.MySQL.CreateView {
		return false, nil
	}
	viewName := strings.TrimSpace(s.cfg.Analysis.ViewName)
	if !safeSQLIdentPattern.MatchString(viewName) {
		return false, nil
	}
	viewSQL := fmt.Sprintf(analysisViewTemplate, viewName)
	if _, err := s.db.ExecContext(ctx, viewSQL); err != nil {
		if isViewPrivilegeError(err) {
			return false, nil
		}
		return false, fmt.Errorf("create view: %w", err)
	}
	return true, nil
}

var module3CoreSchemaStatements = []string{
	"CREATE TABLE IF NOT EXISTS alert_logs (\n" +
		"\tid BIGINT AUTO_INCREMENT PRIMARY KEY,\n" +
		"\tevent_id VARCHAR(64) NOT NULL UNIQUE,\n" +
		"\thost_id VARCHAR(64),\n" +
		"\tuser_id VARCHAR(64),\n" +
		"\tfile_path VARCHAR(512),\n" +
		"\tfile_hash VARCHAR(128),\n" +
		"\t`sensitive` BOOLEAN DEFAULT FALSE,\n" +
		"\tsensitive_type VARCHAR(128),\n" +
		"\trisk_level ENUM('critical','high','medium','low','info'),\n" +
		"\told_risk_level ENUM('critical','high','medium','low','info'),\n" +
		"\tprocess_name VARCHAR(256),\n" +
		"\tprocess_path VARCHAR(512),\n" +
		"\ttarget VARCHAR(512),\n" +
		"\toperation VARCHAR(64),\n" +
		"\tsensitive_file_id VARCHAR(64),\n" +
		"\tis_merge_event BOOLEAN DEFAULT FALSE,\n" +
		"\tfile_count INT DEFAULT 1,\n" +
		"\tfiles_json JSON,\n" +
		"\tfalse_positive_reason TEXT,\n" +
		"\tagent_verdict ENUM('false_positive','true_alert','uncertain'),\n" +
		"\tagent_confidence DECIMAL(4,3),\n" +
		"\tagent_explanation TEXT,\n" +
		"\trecall_score DECIMAL(4,3) DEFAULT 0,\n" +
		"\ttimestamp BIGINT,\n" +
		"\tcreated_at DATETIME DEFAULT CURRENT_TIMESTAMP,\n" +
		"\tINDEX idx_timestamp (timestamp),\n" +
		"\tINDEX idx_user (user_id),\n" +
		"\tINDEX idx_risk (risk_level),\n" +
		"\tINDEX idx_agent_verdict (agent_verdict),\n" +
		"\tINDEX idx_created (created_at)\n" +
		")",
	`CREATE TABLE IF NOT EXISTS whitelist_rules (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		rule_name VARCHAR(256) NOT NULL,
		logic ENUM('AND','OR') DEFAULT 'OR',
		process_name VARCHAR(256),
		user_id VARCHAR(64),
		file_path_pattern VARCHAR(512),
		time_window_start TIME,
		time_window_end TIME,
		enabled BOOLEAN DEFAULT TRUE,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
	)`,
	`CREATE TABLE IF NOT EXISTS false_positive_library (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		scenario_key VARCHAR(512) NOT NULL UNIQUE,
		host_id VARCHAR(64),
		user_id VARCHAR(64),
		sensitive_type VARCHAR(128),
		risk_level VARCHAR(32),
		process_name VARCHAR(256),
		process_path VARCHAR(512),
		target VARCHAR(512),
		operation VARCHAR(64),
		reason TEXT,
		embedding_json LONGTEXT,
		hit_count INT DEFAULT 1,
		last_seen_at DATETIME,
		expired_at DATETIME NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		INDEX idx_expired (expired_at),
		INDEX idx_user (user_id),
		INDEX idx_process (process_name),
		INDEX idx_last_seen (last_seen_at)
	)`,
}

var baseSchemaStatements = []string{
	`CREATE TABLE IF NOT EXISTS dim_departments (
		dept_id VARCHAR(64) PRIMARY KEY,
		dept_name VARCHAR(128) NOT NULL,
		parent_dept_id VARCHAR(64),
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)`,
	`CREATE TABLE IF NOT EXISTS dim_users (
		user_id VARCHAR(64) PRIMARY KEY,
		user_name VARCHAR(128) NOT NULL,
		dept_id VARCHAR(64),
		title VARCHAR(128),
		status VARCHAR(32) DEFAULT 'active',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		INDEX idx_dim_users_dept_id (dept_id)
	)`,
	`CREATE TABLE IF NOT EXISTS dim_hosts (
		host_id VARCHAR(64) PRIMARY KEY,
		host_name VARCHAR(128) NOT NULL,
		host_ip VARCHAR(64),
		os_type VARCHAR(32),
		owner_user_id VARCHAR(64),
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		INDEX idx_dim_hosts_owner_user_id (owner_user_id)
	)`,
	`CREATE TABLE IF NOT EXISTS analysis_reports (
		report_id BIGINT AUTO_INCREMENT PRIMARY KEY,
		session_id VARCHAR(64),
		report_type VARCHAR(64),
		query_text TEXT,
		requested_role VARCHAR(32) DEFAULT 'analyst',
		filters_json JSON,
		report_markdown LONGTEXT,
		report_html LONGTEXT,
		chart_payload_json JSON,
		status VARCHAR(32) DEFAULT 'draft',
		error_message TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)`,
}

type columnMigration struct {
	tableName  string
	columnName string
	alterSQL   string
}

var baseSchemaMigrations = []columnMigration{
	{
		tableName:  "analysis_reports",
		columnName: "error_message",
		alterSQL:   `ALTER TABLE analysis_reports ADD COLUMN error_message TEXT AFTER status`,
	},
	{
		tableName:  "analysis_reports",
		columnName: "requested_role",
		alterSQL:   `ALTER TABLE analysis_reports ADD COLUMN requested_role VARCHAR(32) DEFAULT 'analyst' AFTER query_text`,
	},
}

func (s *SchemaStore) ensureColumn(ctx context.Context, migration columnMigration) error {
	exists, err := s.columnExists(ctx, migration.tableName, migration.columnName)
	if err != nil {
		return err
	}
	if exists {
		return nil
	}
	if _, err := s.db.ExecContext(ctx, migration.alterSQL); err != nil {
		return err
	}
	return nil
}

func (s *SchemaStore) columnExists(ctx context.Context, tableName, columnName string) (bool, error) {
	var count int
	err := s.db.QueryRowContext(ctx, `
SELECT COUNT(*)
FROM information_schema.COLUMNS
WHERE TABLE_SCHEMA = DATABASE()
  AND TABLE_NAME = ?
  AND COLUMN_NAME = ?`,
		tableName,
		columnName,
	).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (s *SchemaStore) viewExists(ctx context.Context, viewName string) (bool, error) {
	var count int
	err := s.db.QueryRowContext(ctx, `
SELECT COUNT(*)
FROM information_schema.VIEWS
WHERE TABLE_SCHEMA = DATABASE()
  AND TABLE_NAME = ?`,
		viewName,
	).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

const analysisEnrichedSelect = `
SELECT
	al.id,
	al.event_id,
	al.host_id,
	al.user_id,
	al.sensitive,
	du.dept_id,
	al.file_path,
	al.file_hash,
	CASE
		WHEN al.file_path IS NULL OR al.file_path = '' OR INSTR(al.file_path, '.') = 0 THEN ''
		ELSE LOWER(SUBSTRING_INDEX(al.file_path, '.', -1))
	END AS file_ext,
	CASE
		WHEN LOWER(SUBSTRING_INDEX(al.file_path, '.', -1)) IN ('txt','csv','json','xml','md') THEN 'text'
		WHEN LOWER(SUBSTRING_INDEX(al.file_path, '.', -1)) IN ('doc','docx','xls','xlsx','ppt','pptx','pdf') THEN 'office_doc'
		WHEN LOWER(SUBSTRING_INDEX(al.file_path, '.', -1)) IN ('java','go','py','js','ts','sql','yaml','yml','ini','conf') THEN 'source_code'
		WHEN LOWER(SUBSTRING_INDEX(al.file_path, '.', -1)) IN ('properties','env','toml','cfg') THEN 'config'
		WHEN LOWER(SUBSTRING_INDEX(al.file_path, '.', -1)) IN ('png','jpg','jpeg','bmp','gif','webp') THEN 'image'
		WHEN LOWER(SUBSTRING_INDEX(al.file_path, '.', -1)) IN ('zip','rar','7z','tar','gz') THEN 'archive'
		WHEN LOWER(SUBSTRING_INDEX(al.file_path, '.', -1)) IN ('exe','dll','bin','so') THEN 'binary'
		ELSE 'other'
	END AS file_category,
	al.sensitive_file_id,
	al.sensitive_type,
	al.risk_level,
	al.old_risk_level,
	al.process_name,
	al.process_path,
	al.target,
	CASE
		WHEN LOWER(al.process_name) IN ('chrome.exe','msedge.exe','firefox.exe') THEN 'browser'
		WHEN LOWER(al.process_name) IN ('outlook.exe','foxmail.exe') THEN 'mail'
		WHEN LOWER(al.process_name) IN ('wechat.exe','qq.exe','dingtalk.exe','lark.exe') THEN 'im'
		WHEN LOWER(al.process_name) IN ('baidunetdisk.exe','onedrive.exe','dropbox.exe') THEN 'netdisk'
		WHEN LOWER(al.process_name) IN ('winrar.exe','7z.exe') THEN 'archive'
		WHEN al.target REGEXP '^(https?://|www\\.)' THEN 'browser'
		WHEN al.target REGEXP '^[^@[:space:]]+@[^@[:space:]]+\\.[^@[:space:]]+$' THEN 'mail'
		WHEN LOWER(al.target) REGEXP '(wechat|wxid|qq|dingtalk|lark|slack)' THEN 'im'
		WHEN LOWER(al.target) REGEXP '(dropbox|onedrive|googledrive|drive\\.google|pan\\.baidu|baidunetdisk|box\\.com)' THEN 'netdisk'
		WHEN LOWER(al.target) REGEXP '\\.(zip|rar|7z|tar|gz)$' THEN 'archive'
		ELSE 'unknown'
	END AS channel_type,
	al.operation,
	CASE
		WHEN al.operation = 'open' THEN 'file_open'
		WHEN al.operation = 'read' THEN 'file_read'
		WHEN al.operation = 'copy' THEN 'file_copy'
		WHEN al.operation = 'compress' THEN 'file_compress'
		WHEN al.operation = 'upload' THEN 'file_upload'
		WHEN al.operation = 'send' THEN 'file_send'
		WHEN al.operation = 'download' THEN 'file_download'
		WHEN al.operation = 'rename' THEN 'file_rename'
		WHEN al.operation = 'delete' THEN 'file_delete'
		ELSE 'file_unknown'
	END AS event_type,
	al.is_merge_event,
	al.file_count,
	al.files_json,
	al.false_positive_reason,
	al.agent_verdict,
	al.agent_confidence,
	al.agent_explanation,
	al.recall_score,
	al.timestamp,
	al.created_at
FROM alert_logs al
LEFT JOIN dim_users du ON du.user_id = al.user_id
`

const analysisViewTemplate = `
CREATE VIEW %s AS
` + analysisEnrichedSelect

func isViewPrivilegeError(err error) bool {
	if err == nil {
		return false
	}
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "create view command denied") ||
		strings.Contains(message, "drop command denied") ||
		strings.Contains(message, "alter command denied")
}
