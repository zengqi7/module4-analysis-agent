package store

import (
	"context"
	"database/sql"
	"strings"

	"module4-analysis-agent/internal/model"
)

func (s *AnalysisStore) SaveReport(ctx context.Context, report model.SavedReport) (int64, error) {
	queryCtx, cancel := s.queryContext(ctx)
	defer cancel()

	result, err := s.db.ExecContext(queryCtx, `
INSERT INTO analysis_reports (
	session_id,
	report_type,
	query_text,
	requested_role,
	filters_json,
	report_markdown,
	report_html,
	chart_payload_json,
	status,
	error_message
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		report.SessionID,
		report.ReportType,
		report.QueryText,
		report.RequestedRole,
		nullableJSONString(report.FiltersJSON),
		report.ReportMarkdown,
		report.ReportHTML,
		nullableJSONString(report.ChartPayloadJSON),
		report.Status,
		report.ErrorMessage,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (s *AnalysisStore) UpdateReport(ctx context.Context, report model.SavedReport) error {
	queryCtx, cancel := s.queryContext(ctx)
	defer cancel()

	_, err := s.db.ExecContext(queryCtx, `
UPDATE analysis_reports
SET
	report_markdown = ?,
	report_html = ?,
	chart_payload_json = ?,
	status = ?,
	error_message = ?
WHERE report_id = ?`,
		report.ReportMarkdown,
		report.ReportHTML,
		nullableJSONString(report.ChartPayloadJSON),
		report.Status,
		report.ErrorMessage,
		report.ReportID,
	)
	return err
}

func (s *AnalysisStore) DeleteReport(ctx context.Context, reportID int64) (bool, error) {
	queryCtx, cancel := s.queryContext(ctx)
	defer cancel()

	result, err := s.db.ExecContext(queryCtx, `
DELETE FROM analysis_reports
WHERE report_id = ?`, reportID)
	if err != nil {
		return false, err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	return rowsAffected > 0, nil
}

func nullableJSONString(value string) any {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return value
}

func (s *AnalysisStore) ListReports(ctx context.Context, sessionID string, limit int) ([]model.ReportListItem, int, error) {
	if limit <= 0 || limit > s.cfg.Analysis.QueryMaxLimit {
		limit = 20
	}

	where := ""
	args := []any{}
	countArgs := []any{}
	if sessionID != "" {
		where = " WHERE session_id = ?"
		args = append(args, sessionID)
		countArgs = append(countArgs, sessionID)
	}

	var total int
	countQuery := "SELECT COUNT(*) FROM analysis_reports" + where
	queryCtx, cancel := s.queryContext(ctx)
	defer cancel()

	if err := s.db.QueryRowContext(queryCtx, countQuery, countArgs...).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := `
SELECT report_id, session_id, report_type, query_text, requested_role, status, created_at
FROM analysis_reports` + where + `
ORDER BY report_id DESC
LIMIT ?`
	args = append(args, limit)

	rows, err := s.db.QueryContext(queryCtx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]model.ReportListItem, 0, limit)
	for rows.Next() {
		var item model.ReportListItem
		if err := rows.Scan(
			&item.ReportID,
			&item.SessionID,
			&item.ReportType,
			&item.QueryText,
			&item.RequestedRole,
			&item.Status,
			&item.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, total, rows.Err()
}

func (s *AnalysisStore) GetReport(ctx context.Context, reportID int64) (model.ReportDetail, bool, error) {
	var report model.ReportDetail
	var filtersJSON sql.NullString
	var reportHTML sql.NullString
	var chartPayloadJSON sql.NullString
	var errorMessage sql.NullString

	queryCtx, cancel := s.queryContext(ctx)
	defer cancel()

	err := s.db.QueryRowContext(queryCtx, `
SELECT
	report_id,
	session_id,
	report_type,
	query_text,
	requested_role,
	CAST(filters_json AS CHAR),
	report_markdown,
	report_html,
	CAST(chart_payload_json AS CHAR),
	status,
	error_message,
	created_at
FROM analysis_reports
WHERE report_id = ?`, reportID).Scan(
		&report.ReportID,
		&report.SessionID,
		&report.ReportType,
		&report.QueryText,
		&report.RequestedRole,
		&filtersJSON,
		&report.ReportMarkdown,
		&reportHTML,
		&chartPayloadJSON,
		&report.Status,
		&errorMessage,
		&report.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return model.ReportDetail{}, false, nil
		}
		return model.ReportDetail{}, false, err
	}

	report.FiltersJSON = filtersJSON.String
	report.ReportHTML = reportHTML.String
	report.ChartPayloadJSON = chartPayloadJSON.String
	report.ErrorMessage = errorMessage.String
	return report, true, nil
}
