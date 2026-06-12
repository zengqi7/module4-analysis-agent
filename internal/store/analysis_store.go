package store

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"strings"
	"time"

	"module4-analysis-agent/internal/config"
	"module4-analysis-agent/internal/model"
)

type AnalysisStore struct {
	db      *sql.DB
	cfg     config.Config
	useView bool
}

func NewAnalysisStore(db *sql.DB, cfg config.Config) *AnalysisStore {
	return &AnalysisStore{
		db:      db,
		cfg:     cfg,
		useView: strings.EqualFold(strings.TrimSpace(cfg.Analysis.SchemaMode), "view") && strings.TrimSpace(cfg.Analysis.ViewName) != "",
	}
}

func (s *AnalysisStore) Ping(ctx context.Context) error {
	queryCtx, cancel := s.queryContext(ctx)
	defer cancel()
	return s.db.PingContext(queryCtx)
}

func (s *AnalysisStore) LoadPreview(ctx context.Context, limit int) ([]model.AlertPreview, error) {
	if limit <= 0 || limit > s.cfg.Analysis.QueryMaxLimit {
		limit = 10
	}

	query := fmt.Sprintf(`
SELECT
	v.event_id, v.host_id, v.user_id, v.sensitive, v.sensitive_type, v.risk_level,
	v.process_name, v.target, v.operation, v.event_type, v.file_category, v.channel_type,
	COALESCE(v.agent_verdict, ''), COALESCE(v.agent_confidence, 0), v.timestamp
FROM %s
ORDER BY v.timestamp DESC
LIMIT ?`, s.analysisSource("v"))

	queryCtx, cancel := s.queryContext(ctx)
	defer cancel()

	rows, err := s.db.QueryContext(queryCtx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []model.AlertPreview
	for rows.Next() {
		var item model.AlertPreview
		if err := rows.Scan(
			&item.EventID,
			&item.HostID,
			&item.UserID,
			&item.Sensitive,
			&item.SensitiveType,
			&item.RiskLevel,
			&item.ProcessName,
			&item.Target,
			&item.Operation,
			&item.EventType,
			&item.FileCategory,
			&item.ChannelType,
			&item.AgentVerdict,
			&item.AgentConfidence,
			&item.Timestamp,
		); err != nil {
			return nil, err
		}
		results = append(results, item)
	}
	return results, rows.Err()
}

var safeSQLIdentPattern = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)

func (s *AnalysisStore) analysisSource(alias string) string {
	trimmedAlias := strings.TrimSpace(alias)
	if trimmedAlias == "" {
		trimmedAlias = "v"
	}
	if s.useView {
		viewName := strings.TrimSpace(s.cfg.Analysis.ViewName)
		if safeSQLIdentPattern.MatchString(viewName) {
			return fmt.Sprintf("%s %s", viewName, trimmedAlias)
		}
		// fallback: view name does not pass identifier check → use inline select
	}
	return fmt.Sprintf("(\n%s\n) %s", strings.TrimSpace(analysisEnrichedSelect), trimmedAlias)
}

func (s *AnalysisStore) SetSourceMode(useView bool) {
	s.useView = useView &&
		strings.EqualFold(strings.TrimSpace(s.cfg.Analysis.SchemaMode), "view") &&
		strings.TrimSpace(s.cfg.Analysis.ViewName) != ""
}

func (s *AnalysisStore) queryContext(ctx context.Context) (context.Context, context.CancelFunc) {
	timeout := time.Duration(s.cfg.Analysis.QueryTimeoutMS) * time.Millisecond
	if timeout <= 0 {
		return context.WithCancel(ctx)
	}
	if deadline, ok := ctx.Deadline(); ok && time.Until(deadline) <= timeout {
		return context.WithCancel(ctx)
	}
	return context.WithTimeout(ctx, timeout)
}
