CREATE TABLE IF NOT EXISTS dim_departments (
  dept_id VARCHAR(64) PRIMARY KEY,
  dept_name VARCHAR(128) NOT NULL,
  parent_dept_id VARCHAR(64),
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS dim_users (
  user_id VARCHAR(64) PRIMARY KEY,
  user_name VARCHAR(128) NOT NULL,
  dept_id VARCHAR(64),
  title VARCHAR(128),
  status VARCHAR(32) DEFAULT 'active',
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
  INDEX idx_dim_users_dept_id (dept_id)
);

CREATE TABLE IF NOT EXISTS dim_hosts (
  host_id VARCHAR(64) PRIMARY KEY,
  host_name VARCHAR(128) NOT NULL,
  host_ip VARCHAR(64),
  os_type VARCHAR(32),
  owner_user_id VARCHAR(64),
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
  INDEX idx_dim_hosts_owner_user_id (owner_user_id)
);

CREATE TABLE IF NOT EXISTS analysis_reports (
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
);

ALTER TABLE analysis_reports
  ADD COLUMN error_message TEXT AFTER status;

ALTER TABLE analysis_reports
  ADD COLUMN requested_role VARCHAR(32) DEFAULT 'analyst' AFTER query_text;

DROP VIEW IF EXISTS vw_alert_logs_enriched;

CREATE VIEW vw_alert_logs_enriched AS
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
LEFT JOIN dim_users du ON du.user_id = al.user_id;
