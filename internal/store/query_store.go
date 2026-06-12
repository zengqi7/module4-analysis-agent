package store

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"module4-analysis-agent/internal/model"
)

func (s *AnalysisStore) QueryByIntent(ctx context.Context, intent model.QueryIntent) (model.QueryResult, error) {
	switch intent.QueryType {
	case "top_departments":
		return s.queryTopDepartments(ctx, intent)
	case "top_channels":
		return s.queryTopChannels(ctx, intent)
	case "risk_trend":
		return s.queryRiskTrend(ctx, intent)
	case "false_positive_trend":
		return s.queryFalsePositiveTrend(ctx, intent)
	case "false_positive_patterns":
		return s.queryFalsePositivePatterns(ctx, intent)
	case "high_risk_events":
		return s.queryHighRiskEvents(ctx, intent)
	case "agent_verdict_summary":
		return s.queryAgentVerdictSummary(ctx, intent)
	case "whitelist_rules":
		return s.queryWhitelistRules(ctx, intent)
	case "user_sensitive_files":
		return s.queryUserSensitiveFiles(ctx, intent)
	default:
		return s.queryRecentAlerts(ctx, intent)
	}
}

func (s *AnalysisStore) queryTopDepartments(ctx context.Context, intent model.QueryIntent) (model.QueryResult, error) {
	joins, where, args := s.buildAlertScope("v", intent, true)
	query := fmt.Sprintf(`
SELECT
	COALESCE(dd.dept_name, 'unknown') AS department_name,
	COUNT(*) AS event_count
FROM %s
LEFT JOIN dim_departments dd ON dd.dept_id = v.dept_id
%s
WHERE %s
GROUP BY dd.dept_name
ORDER BY event_count DESC
LIMIT ?`, s.analysisSource("v"), joins, where)
	args = append(args, intent.Limit)
	return s.scanRows(ctx, query, args...)
}

func (s *AnalysisStore) queryTopChannels(ctx context.Context, intent model.QueryIntent) (model.QueryResult, error) {
	joins, where, args := s.buildAlertScope("v", intent, true)
	query := fmt.Sprintf(`
SELECT
	COALESCE(channel_type, 'unknown') AS channel_type,
	COUNT(*) AS event_count
FROM %s
%s
WHERE %s
GROUP BY channel_type
ORDER BY event_count DESC
LIMIT ?`, s.analysisSource("v"), joins, where)
	args = append(args, intent.Limit)
	return s.scanRows(ctx, query, args...)
}

func (s *AnalysisStore) queryRiskTrend(ctx context.Context, intent model.QueryIntent) (model.QueryResult, error) {
	joins, where, args := s.buildAlertScope("v", intent, true)
	query := fmt.Sprintf(`
SELECT
	DATE(FROM_UNIXTIME(v.timestamp)) AS day,
	COUNT(*) AS event_count
FROM %s
%s
WHERE %s
GROUP BY DATE(FROM_UNIXTIME(v.timestamp))
ORDER BY day ASC
LIMIT ?`, s.analysisSource("v"), joins, where)
	args = append(args, intent.Limit)
	return s.scanRows(ctx, query, args...)
}

func (s *AnalysisStore) queryFalsePositiveTrend(ctx context.Context, intent model.QueryIntent) (model.QueryResult, error) {
	joins, where, args := s.buildAlertScope("v", intent, true)
	where = where + " AND v.agent_verdict = ?"
	args = append(args, "false_positive")
	query := fmt.Sprintf(`
SELECT
	DATE(FROM_UNIXTIME(v.timestamp)) AS day,
	COUNT(*) AS false_positive_count
FROM %s
%s
WHERE %s
GROUP BY DATE(FROM_UNIXTIME(v.timestamp))
ORDER BY day ASC
LIMIT ?`, s.analysisSource("v"), joins, where)
	args = append(args, intent.Limit)
	return s.scanRows(ctx, query, args...)
}

func (s *AnalysisStore) queryFalsePositivePatterns(ctx context.Context, intent model.QueryIntent) (model.QueryResult, error) {
	query := `
SELECT
	scenario_key,
	COALESCE(user_id, '') AS user_id,
	COALESCE(process_name, '') AS process_name,
	COALESCE(target, '') AS target,
	hit_count,
	last_seen_at,
	expired_at
FROM false_positive_library
ORDER BY hit_count DESC, last_seen_at DESC
LIMIT ?`
	return s.scanRows(ctx, query, intent.Limit)
}

func (s *AnalysisStore) queryHighRiskEvents(ctx context.Context, intent model.QueryIntent) (model.QueryResult, error) {
	intent.Filters.RiskLevels = []string{"critical", "high"}
	joins, where, args := s.buildAlertScope("v", intent, true)
	query := fmt.Sprintf(`
SELECT
	v.event_id,
	v.host_id,
	v.user_id,
	v.file_path,
	v.sensitive_type,
	v.risk_level,
	v.process_name,
	v.target,
	v.operation,
	v.agent_verdict,
	v.agent_confidence,
	v.timestamp
FROM %s
%s
WHERE %s
ORDER BY v.timestamp DESC
LIMIT ?`, s.analysisSource("v"), joins, where)
	args = append(args, intent.Limit)
	return s.scanRows(ctx, query, args...)
}

func (s *AnalysisStore) queryAgentVerdictSummary(ctx context.Context, intent model.QueryIntent) (model.QueryResult, error) {
	joins, where, args := s.buildAlertScope("v", intent, true)
	query := fmt.Sprintf(`
SELECT
	COALESCE(v.agent_verdict, 'unknown') AS agent_verdict,
	COUNT(*) AS event_count,
	ROUND(AVG(COALESCE(v.agent_confidence, 0)), 3) AS avg_confidence
FROM %s
%s
WHERE %s
GROUP BY v.agent_verdict
ORDER BY event_count DESC
LIMIT ?`, s.analysisSource("v"), joins, where)
	args = append(args, intent.Limit)
	return s.scanRows(ctx, query, args...)
}

func (s *AnalysisStore) queryWhitelistRules(ctx context.Context, intent model.QueryIntent) (model.QueryResult, error) {
	query := `
SELECT
	id,
	rule_name,
	logic,
	COALESCE(process_name, '') AS process_name,
	COALESCE(user_id, '') AS user_id,
	enabled,
	updated_at
FROM whitelist_rules
ORDER BY enabled DESC, updated_at DESC
LIMIT ?`
	return s.scanRows(ctx, query, intent.Limit)
}

func (s *AnalysisStore) queryUserSensitiveFiles(ctx context.Context, intent model.QueryIntent) (model.QueryResult, error) {
	joins, where, args := s.buildAlertScope("v", intent, true)
	query := fmt.Sprintf(`
SELECT
	v.event_id,
	COALESCE(du.user_name, v.user_id) AS user_name,
	v.file_path,
	v.sensitive_type,
	v.risk_level,
	v.process_name,
	v.operation,
	v.timestamp
FROM %s
LEFT JOIN dim_users du ON du.user_id = v.user_id
%s
WHERE %s
ORDER BY v.timestamp DESC
LIMIT ?`, s.analysisSource("v"), joins, where)
	args = append(args, intent.Limit)
	return s.scanRows(ctx, query, args...)
}

func (s *AnalysisStore) queryRecentAlerts(ctx context.Context, intent model.QueryIntent) (model.QueryResult, error) {
	joins, where, args := s.buildAlertScope("v", intent, true)
	query := fmt.Sprintf(`
SELECT
	v.event_id,
	v.host_id,
	v.user_id,
	v.sensitive,
	v.sensitive_type,
	v.risk_level,
	v.process_name,
	v.target,
	v.operation,
	v.event_type,
	v.file_category,
	v.channel_type,
	v.agent_verdict,
	v.agent_confidence,
	v.timestamp
FROM %s
%s
WHERE %s
ORDER BY v.timestamp DESC
LIMIT ?`, s.analysisSource("v"), joins, where)
	args = append(args, intent.Limit)
	return s.scanRows(ctx, query, args...)
}

func (s *AnalysisStore) buildAlertScope(alias string, intent model.QueryIntent, includeTime bool) (string, string, []any) {
	prefix := alias + "."
	joins := []string{}
	clauses := []string{"1=1"}
	args := []any{}

	if len(intent.Filters.DepartmentNames) > 0 {
		joins = append(joins, "LEFT JOIN dim_departments dd_filter ON dd_filter.dept_id = "+prefix+"dept_id")
	}
	if intent.Filters.UserName != "" {
		joins = append(joins, "LEFT JOIN dim_users du_filter ON du_filter.user_id = "+prefix+"user_id")
	}

	if includeTime {
		clauses = append(clauses, prefix+"timestamp >= ?", prefix+"timestamp <= ?")
		args = append(args, intent.TimeRange.StartTimestamp, intent.TimeRange.EndTimestamp)
	}

	if intent.Filters.Sensitive != nil {
		clauses = append(clauses, prefix+"sensitive = ?")
		args = append(args, *intent.Filters.Sensitive)
	}
	if len(intent.Filters.RiskLevels) > 0 {
		clauses = append(clauses, buildInClause(prefix+"risk_level", len(intent.Filters.RiskLevels)))
		for _, level := range intent.Filters.RiskLevels {
			args = append(args, level)
		}
	}
	if len(intent.Filters.DepartmentNames) > 0 {
		clauses = append(clauses, buildInClause("COALESCE(dd_filter.dept_name, 'unknown')", len(intent.Filters.DepartmentNames)))
		for _, name := range intent.Filters.DepartmentNames {
			args = append(args, name)
		}
	}
	if intent.Filters.UserName != "" {
		clauses = append(clauses, "du_filter.user_name = ?")
		args = append(args, intent.Filters.UserName)
	}
	if len(intent.Filters.Operations) > 0 {
		clauses = append(clauses, buildInClause(prefix+"operation", len(intent.Filters.Operations)))
		for _, operation := range intent.Filters.Operations {
			args = append(args, operation)
		}
	}
	if len(intent.Filters.EventTypes) > 0 {
		clauses = append(clauses, buildInClause(prefix+"event_type", len(intent.Filters.EventTypes)))
		for _, eventType := range intent.Filters.EventTypes {
			args = append(args, eventType)
		}
	}
	if len(intent.Filters.FileCategories) > 0 {
		clauses = append(clauses, buildInClause(prefix+"file_category", len(intent.Filters.FileCategories)))
		for _, category := range intent.Filters.FileCategories {
			args = append(args, category)
		}
	}

	return strings.Join(joins, "\n"), strings.Join(clauses, " AND "), args
}

func buildInClause(field string, count int) string {
	holders := make([]string, count)
	for i := range holders {
		holders[i] = "?"
	}
	return fmt.Sprintf("%s IN (%s)", field, strings.Join(holders, ","))
}

func (s *AnalysisStore) scanRows(ctx context.Context, query string, args ...any) (model.QueryResult, error) {
	if err := validateSafeSelectQuery(query); err != nil {
		return model.QueryResult{}, err
	}
	queryCtx, cancel := s.queryContext(ctx)
	defer cancel()

	rows, err := s.db.QueryContext(queryCtx, query, args...)
	if err != nil {
		return model.QueryResult{}, err
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return model.QueryResult{}, err
	}

	var result []map[string]any
	for rows.Next() {
		values := make([]any, len(columns))
		scans := make([]any, len(columns))
		for i := range values {
			scans[i] = &values[i]
		}
		if err := rows.Scan(scans...); err != nil {
			return model.QueryResult{}, err
		}
		row := map[string]any{}
		for i, col := range columns {
			row[col] = normalizeValue(values[i])
		}
		result = append(result, row)
	}

	return model.QueryResult{
		Rows:       result,
		Total:      len(result),
		SQLPreview: query,
	}, rows.Err()
}

func normalizeValue(v any) any {
	switch value := v.(type) {
	case []byte:
		return string(value)
	default:
		return value
	}
}

var blockedSQLPattern = regexp.MustCompile(
	`\b(insert|update|delete|drop|alter|truncate|create)\b`,
)

var dangerousFuncPattern = regexp.MustCompile(
	`\binto\s+(outfile|dumpfile)\b|\bload_file\s*\(|\breplace\s+into\b`,
)

func validateSafeSelectQuery(query string) error {
	normalized := strings.TrimSpace(strings.ToLower(query))
	if normalized == "" {
		return errors.New("empty query")
	}
	if !strings.HasPrefix(normalized, "select") {
		return errors.New("only select queries are allowed")
	}
	sanitized := sanitizeSQLForValidation(normalized)
	if strings.Contains(sanitized, ";") {
		return errors.New("multi-statement query is not allowed")
	}
	if matches := blockedSQLPattern.FindString(sanitized); matches != "" {
		return fmt.Errorf("blocked keyword in query: %s", matches)
	}
	if dangerousFuncPattern.MatchString(sanitized) {
		return errors.New("dangerous function or clause in query")
	}
	if !strings.Contains(normalized, " limit ?") && !strings.Contains(normalized, "limit ") {
		return errors.New("query must include limit")
	}
	return nil
}

func sanitizeSQLForValidation(query string) string {
	var b strings.Builder
	b.Grow(len(query))

	inSingleQuote := false
	inDoubleQuote := false
	inBacktick := false

	for i := 0; i < len(query); i++ {
		ch := query[i]

		switch ch {
		case '\'':
			if !inDoubleQuote && !inBacktick {
				inSingleQuote = !inSingleQuote
				b.WriteByte(' ')
				continue
			}
		case '"':
			if !inSingleQuote && !inBacktick {
				inDoubleQuote = !inDoubleQuote
				b.WriteByte(' ')
				continue
			}
		case '`':
			if !inSingleQuote && !inDoubleQuote {
				inBacktick = !inBacktick
				b.WriteByte(' ')
				continue
			}
		}

		if inSingleQuote || inDoubleQuote || inBacktick {
			b.WriteByte(' ')
			continue
		}

		b.WriteByte(ch)
	}

	return b.String()
}
