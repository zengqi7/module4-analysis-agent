package service

import (
	"fmt"
	"strings"

	"module4-analysis-agent/internal/model"
)

const (
	roleAdmin   = "admin"
	roleAnalyst = "analyst"
	roleViewer  = "viewer"
)

func normalizeRole(role string) string {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case roleAdmin:
		return roleAdmin
	case roleViewer:
		return roleViewer
	default:
		return roleAnalyst
	}
}

func maskRowsForRole(rows []map[string]any, role string) []map[string]any {
	role = normalizeRole(role)
	if role == roleAdmin {
		return rows
	}

	masked := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		next := map[string]any{}
		for k, v := range row {
			next[k] = v
		}

		switch role {
		case roleViewer:
			delete(next, "file_path")
			delete(next, "target")
			delete(next, "event_id")
			delete(next, "host_id")
			delete(next, "user_id")
			delete(next, "user_name")
		case roleAnalyst:
			if value, ok := next["file_path"].(string); ok {
				next["file_path"] = maskFilePath(value)
			}
			if value, ok := next["target"].(string); ok {
				next["target"] = maskTarget(value)
			}
			if value, ok := next["user_name"].(string); ok {
				next["user_name"] = maskUserName(value)
			}
		}

		masked = append(masked, next)
	}
	return masked
}

func maskFilePath(value string) string {
	if value == "" {
		return value
	}
	parts := strings.Split(strings.ReplaceAll(value, "\\", "/"), "/")
	if len(parts) <= 2 {
		return "***"
	}
	filename := parts[len(parts)-1]
	return fmt.Sprintf("%s/%s/***/%s", parts[0], parts[1], maskFilename(filename))
}

func maskFilename(value string) string {
	if len(value) <= 4 {
		return "***"
	}
	return value[:2] + "***"
}

func maskTarget(value string) string {
	if value == "" {
		return value
	}
	if strings.Contains(value, "@") {
		parts := strings.SplitN(value, "@", 2)
		if len(parts[0]) <= 1 {
			return "*@" + parts[1]
		}
		return parts[0][:1] + "***@" + parts[1]
	}
	if idx := strings.Index(value, "/"); idx > 0 {
		return value[:idx]
	}
	return value
}

func maskUserName(value string) string {
	runes := []rune(value)
	if len(runes) <= 1 {
		return "*"
	}
	return string(runes[0]) + "**"
}

func sanitizeReportList(role string, items []model.ReportListItem) []model.ReportListItem {
	role = normalizeRole(role)
	sanitized := make([]model.ReportListItem, 0, len(items))
	for _, item := range items {
		next := item
		if isReportDowngraded(role, item.RequestedRole) || role == roleViewer {
			next.QueryText = ""
		}
		sanitized = append(sanitized, next)
	}
	return sanitized
}

func sanitizeReportDetail(role string, report model.ReportDetail) model.ReportDetail {
	role = normalizeRole(role)
	if role == roleViewer {
		report.QueryText = ""
		report.FiltersJSON = ""
		report.ChartPayloadJSON = ""
		if isReportDowngraded(role, report.RequestedRole) {
			report.ReportMarkdown = ""
			report.ReportHTML = ""
		}
		return report
	}

	if isReportDowngraded(role, report.RequestedRole) {
		report.QueryText = ""
		report.FiltersJSON = ""
		report.ReportMarkdown = ""
		report.ReportHTML = ""
		report.ChartPayloadJSON = ""
	}
	return report
}

func isReportDowngraded(viewerRole, generatedRole string) bool {
	return roleRank(normalizeRole(viewerRole)) > roleRank(normalizeRole(generatedRole))
}

func roleRank(role string) int {
	switch normalizeRole(role) {
	case roleAdmin:
		return 0
	case roleAnalyst:
		return 1
	default:
		return 2
	}
}
