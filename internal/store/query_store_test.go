package store

import (
	"strings"
	"testing"

	"module4-analysis-agent/internal/model"
)

func TestBuildAlertScope(t *testing.T) {
	s := &AnalysisStore{}
	s.cfg.Analysis.QueryMaxLimit = 100

	sensitive := true
	intent := model.QueryIntent{
		TimeRange: model.TimeRange{
			StartTimestamp: 10,
			EndTimestamp:   20,
		},
		Filters: model.QueryFilters{
			Sensitive:       &sensitive,
			RiskLevels:      []string{"high", "critical"},
			DepartmentNames: []string{"finance"},
			UserName:        "alice",
			Operations:      []string{"upload"},
			FileCategories:  []string{"office_doc"},
		},
	}

	joins, where, args := s.buildAlertScope("v", intent, true)
	if !strings.Contains(joins, "LEFT JOIN dim_departments dd_filter") {
		t.Fatalf("expected department filter join, got %s", joins)
	}
	if !strings.Contains(joins, "LEFT JOIN dim_users du_filter") {
		t.Fatalf("expected user filter join, got %s", joins)
	}
	if !strings.Contains(where, "v.timestamp >= ?") {
		t.Fatalf("expected timestamp lower bound")
	}
	if !strings.Contains(where, "v.sensitive = ?") {
		t.Fatalf("expected sensitive clause")
	}
	if !strings.Contains(where, "COALESCE(dd_filter.dept_name, 'unknown') IN (?)") {
		t.Fatalf("expected department filter clause, got %s", where)
	}
	if !strings.Contains(where, "du_filter.user_name = ?") {
		t.Fatalf("expected user filter clause, got %s", where)
	}
	if !strings.Contains(where, "v.risk_level IN (?,?)") {
		t.Fatalf("expected risk in clause, got %s", where)
	}
	if len(args) != 9 {
		t.Fatalf("expected 9 args, got %d", len(args))
	}
}

func TestBuildInClause(t *testing.T) {
	got := buildInClause("risk_level", 3)
	if got != "risk_level IN (?,?,?)" {
		t.Fatalf("unexpected in clause: %s", got)
	}
}

func TestValidateSafeSelectQuery(t *testing.T) {
	if err := validateSafeSelectQuery("SELECT * FROM vw_alert_logs_enriched LIMIT ?"); err != nil {
		t.Fatalf("expected valid query, got %v", err)
	}
	if err := validateSafeSelectQuery("SELECT CASE WHEN operation = 'delete' THEN 'file_delete' ELSE 'file_open' END AS event_type FROM alert_logs LIMIT ?"); err != nil {
		t.Fatalf("expected quoted delete literal to be allowed, got %v", err)
	}
	if err := validateSafeSelectQuery("DELETE FROM alert_logs"); err == nil {
		t.Fatalf("expected delete query to be rejected")
	}
	if err := validateSafeSelectQuery("SELECT * FROM alert_logs; DROP TABLE alert_logs"); err == nil {
		t.Fatalf("expected multi-statement query to be rejected")
	}
	if err := validateSafeSelectQuery("SELECT * FROM alert_logs"); err == nil {
		t.Fatalf("expected query without limit to be rejected")
	}
	if err := validateSafeSelectQuery("SELECT * FROM alert_logs INTO OUTFILE '/tmp/dump' LIMIT 10"); err == nil {
		t.Fatalf("expected into outfile query to be rejected")
	}
	if err := validateSafeSelectQuery("SELECT LOAD_FILE('/etc/passwd') AS content LIMIT 1"); err == nil {
		t.Fatalf("expected load_file query to be rejected")
	}
	if err := validateSafeSelectQuery("SELECT * FROM alert_logs WHERE REPLACE(file_path, '\\\\', '/') LIKE '/home/%' LIMIT 10"); err != nil {
		t.Fatalf("expected valid REPLACE() function query to pass, got %v", err)
	}
	if err := validateSafeSelectQuery("REPLACE INTO alert_logs VALUES (1) LIMIT 1"); err == nil {
		t.Fatalf("expected replace into statement to be rejected")
	}
}

func TestSanitizeSQLForValidationRemovesQuotedContent(t *testing.T) {
	got := sanitizeSQLForValidation("select 'delete', `drop`, \"create\" from alert_logs limit ?")
	if strings.Contains(got, "delete") || strings.Contains(got, "drop") || strings.Contains(got, "create") {
		t.Fatalf("expected quoted content to be stripped, got %q", got)
	}
}

func TestAnalysisSourceUsesViewWhenEnabled(t *testing.T) {
	s := &AnalysisStore{}
	s.cfg.Analysis.SchemaMode = "view"
	s.cfg.Analysis.ViewName = "vw_alert_logs_enriched"
	s.SetSourceMode(true)

	got := s.analysisSource("v")
	if got != "vw_alert_logs_enriched v" {
		t.Fatalf("expected view source, got %s", got)
	}
}

func TestAnalysisSourceRejectsUnsafeViewName(t *testing.T) {
	s := &AnalysisStore{}
	s.cfg.Analysis.SchemaMode = "view"
	s.cfg.Analysis.ViewName = "vw_alert_logs_enriched; DROP TABLE alert_logs"
	s.SetSourceMode(true)

	got := s.analysisSource("v")
	if !strings.HasPrefix(got, "(\nSELECT") {
		t.Fatalf("expected inline select fallback for unsafe view name, got %s", got)
	}
}

func TestAnalysisSourceFallsBackToInlineSelect(t *testing.T) {
	s := &AnalysisStore{}
	s.cfg.Analysis.SchemaMode = "view"
	s.cfg.Analysis.ViewName = "vw_alert_logs_enriched"
	s.SetSourceMode(false)

	got := s.analysisSource("v")
	if !strings.HasPrefix(got, "(\nSELECT") {
		t.Fatalf("expected inline select source, got %s", got)
	}
	if !strings.HasSuffix(got, ") v") {
		t.Fatalf("expected aliased inline source, got %s", got)
	}
	if !strings.Contains(got, "AS file_category") {
		t.Fatalf("expected inline source to include enriched projection")
	}
}
