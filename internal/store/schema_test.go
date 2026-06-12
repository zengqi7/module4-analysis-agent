package store

import (
	"strings"
	"testing"
)

func TestAnalysisViewTemplateIncludesTargetBasedChannelNormalization(t *testing.T) {
	if !strings.Contains(analysisViewTemplate, "al.target REGEXP '^(https?://|www\\\\.)'") {
		t.Fatalf("expected browser fallback based on target")
	}
	if !strings.Contains(analysisViewTemplate, "al.target REGEXP '^[^@[:space:]]+@[^@[:space:]]+\\\\.[^@[:space:]]+$'") {
		t.Fatalf("expected mail fallback based on target")
	}
	if !strings.Contains(analysisViewTemplate, "LOWER(al.target) REGEXP '(dropbox|onedrive|googledrive|drive\\\\.google|pan\\\\.baidu|baidunetdisk|box\\\\.com)'") {
		t.Fatalf("expected netdisk fallback based on target")
	}
}

func TestBaseSchemaIncludesErrorMessageColumn(t *testing.T) {
	found := false
	for _, stmt := range baseSchemaStatements {
		if strings.Contains(stmt, "error_message TEXT") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected analysis_reports schema to include error_message")
	}
}

func TestBaseSchemaIncludesRequestedRoleColumn(t *testing.T) {
	found := false
	for _, stmt := range baseSchemaStatements {
		if strings.Contains(stmt, "requested_role VARCHAR(32)") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected analysis_reports schema to include requested_role")
	}
}

func TestBaseSchemaMigrationsDeclareExpectedColumns(t *testing.T) {
	foundErrorMessage := false
	foundRequestedRole := false
	for _, migration := range baseSchemaMigrations {
		if migration.tableName != "analysis_reports" {
			continue
		}
		switch migration.columnName {
		case "error_message":
			foundErrorMessage = strings.Contains(migration.alterSQL, "ADD COLUMN error_message")
		case "requested_role":
			foundRequestedRole = strings.Contains(migration.alterSQL, "ADD COLUMN requested_role")
		}
	}
	if !foundErrorMessage {
		t.Fatalf("expected error_message migration")
	}
	if !foundRequestedRole {
		t.Fatalf("expected requested_role migration")
	}
}

func TestModule3CoreSchemaStatementsIncludeRequiredTables(t *testing.T) {
	joined := strings.ToLower(strings.Join(module3CoreSchemaStatements, "\n"))
	for _, snippet := range []string{
		"create table if not exists alert_logs",
		"create table if not exists whitelist_rules",
		"create table if not exists false_positive_library",
	} {
		if !strings.Contains(joined, snippet) {
			t.Fatalf("expected module3 compatibility schema to contain %q", snippet)
		}
	}
}
