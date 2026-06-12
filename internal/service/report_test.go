package service

import (
	"strings"
	"testing"
	"time"

	"module4-analysis-agent/internal/model"
)

func TestBuildReportMarkdown(t *testing.T) {
	intent := model.QueryIntent{
		QueryType: "top_departments",
		TimeRange: model.TimeRange{Label: "last_7_days"},
	}
	summary := []string{"销售部告警量最高。"}
	rows := []map[string]any{
		{"department_name": "Sales", "event_count": 12},
	}

	report := buildReportMarkdown(intent, summary, rows)
	if !strings.Contains(report, "# 模块四分析报告") {
		t.Fatalf("report title missing")
	}
	if !strings.Contains(report, "销售部告警量最高。") {
		t.Fatalf("report summary missing")
	}
}

func TestBuildReportHTML(t *testing.T) {
	intent := model.QueryIntent{
		QueryType: "top_channels",
		TimeRange: model.TimeRange{Label: "last_7_days"},
	}
	summary := []string{"浏览器是最活跃的外发渠道。"}
	rows := []map[string]any{
		{"channel_type": "browser", "event_count": 8},
	}
	charts := []model.ChartSpec{{
		Type:  "bar",
		Title: "外发渠道排行",
		Data: map[string]any{
			"labels": []string{"browser"},
			"values": []any{8},
		},
	}}

	report := buildReportHTML(intent, summary, rows, charts)
	if !strings.Contains(report, "<!doctype html>") {
		t.Fatalf("expected html doctype")
	}
	if !strings.Contains(report, "外发渠道排行") {
		t.Fatalf("expected chart title")
	}
	if !strings.Contains(report, "浏览器是最活跃的外发渠道。") {
		t.Fatalf("expected summary content")
	}
}

func TestOrderedColumnsIsStableAndSorted(t *testing.T) {
	row := map[string]any{
		"z": 1,
		"a": 2,
		"m": 3,
	}

	columns := orderedColumns(row)
	expected := []string{"a", "m", "z"}
	if strings.Join(columns, ",") != strings.Join(expected, ",") {
		t.Fatalf("expected sorted columns %v, got %v", expected, columns)
	}
}

func TestSanitizeReportListForViewer(t *testing.T) {
	items := []model.ReportListItem{{
		ReportID:      1,
		QueryText:     "alice recently accessed sensitive files",
		ReportType:    "user_sensitive_files",
		RequestedRole: "admin",
		CreatedAt:     time.Now(),
	}}

	got := sanitizeReportList("viewer", items)
	if got[0].QueryText != "" {
		t.Fatalf("viewer query text should be hidden")
	}
}

func TestSanitizeReportDetailForViewer(t *testing.T) {
	report := model.ReportDetail{
		ReportID:         1,
		QueryText:        "alice recently accessed sensitive files",
		RequestedRole:    "admin",
		FiltersJSON:      `{"user_name":"alice"}`,
		ReportMarkdown:   "content",
		ReportHTML:       "<p>content</p>",
		ChartPayloadJSON: `[]`,
	}

	got := sanitizeReportDetail("viewer", report)
	if got.QueryText != "" {
		t.Fatalf("viewer query text should be hidden")
	}
	if got.FiltersJSON != "" {
		t.Fatalf("viewer filters should be hidden")
	}
	if got.ReportMarkdown != "" {
		t.Fatalf("viewer markdown should be hidden")
	}
	if got.ReportHTML != "" {
		t.Fatalf("viewer html should be hidden")
	}
	if got.ChartPayloadJSON != "" {
		t.Fatalf("viewer chart payload should be hidden")
	}
}

func TestSanitizeReportDetailKeepsAdminAccessForViewerGeneratedReport(t *testing.T) {
	report := model.ReportDetail{
		ReportID:         1,
		QueryText:        "admin query",
		RequestedRole:    "viewer",
		FiltersJSON:      `{"sensitive":true}`,
		ReportMarkdown:   "content",
		ReportHTML:       "<p>content</p>",
		ChartPayloadJSON: `[]`,
	}

	got := sanitizeReportDetail("admin", report)
	if got.QueryText == "" {
		t.Fatalf("admin should still be able to inspect viewer-generated report")
	}
	if got.FiltersJSON == "" {
		t.Fatalf("admin should still be able to inspect viewer-generated filters")
	}
	if got.ReportMarkdown == "" {
		t.Fatalf("admin should still be able to inspect viewer-generated markdown")
	}
}

func TestSanitizeReportDetailDowngradesAdminGeneratedReportForAnalyst(t *testing.T) {
	report := model.ReportDetail{
		ReportID:         1,
		QueryText:        "admin-only query",
		RequestedRole:    "admin",
		FiltersJSON:      `{"sensitive":true}`,
		ReportMarkdown:   "sensitive markdown",
		ReportHTML:       "<p>sensitive html</p>",
		ChartPayloadJSON: `[]`,
	}

	got := sanitizeReportDetail("analyst", report)
	if got.QueryText != "" {
		t.Fatalf("analyst should not see admin query text from stored report")
	}
	if got.ReportMarkdown != "" {
		t.Fatalf("analyst should not see admin markdown from stored report")
	}
	if got.ReportHTML != "" {
		t.Fatalf("analyst should not see admin html from stored report")
	}
}
