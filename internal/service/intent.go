package service

import (
	"regexp"
	"strings"
	"time"

	"module4-analysis-agent/internal/model"
)

var (
	deptPattern      = regexp.MustCompile(`([\p{Han}A-Za-z0-9_-]{1,20})部门`)
	userRangePattern = regexp.MustCompile(`(?:用户|员工)?([\p{Han}A-Za-z0-9_]{2,20})(最近一个月|近30天|最近7天|近7天|最近24小时|近24小时|本月|last 30 days|last 7 days|last 24 hours|this month|last month|last week)`)
)

func buildIntent(question string, limit int) model.QueryIntent {
	now := time.Now()
	intent := model.QueryIntent{
		QueryType:    detectQueryType(question),
		TimeRange:    detectTimeRange(question, now),
		Filters:      detectFilters(question),
		GroupBy:      "none",
		Metric:       "event_count",
		SortBy:       "timestamp",
		SortOrder:    "desc",
		Limit:        normalizeLimit(limit),
		OutputFormat: "json",
	}

	switch intent.QueryType {
	case "top_departments":
		intent.GroupBy = "department_name"
		intent.SortBy = "event_count"
	case "top_channels":
		intent.GroupBy = "channel_type"
		intent.SortBy = "event_count"
	case "risk_trend", "false_positive_trend":
		intent.GroupBy = "day"
		intent.SortBy = "day"
		intent.SortOrder = "asc"
	case "agent_verdict_summary":
		intent.GroupBy = "agent_verdict"
		intent.SortBy = "event_count"
	case "false_positive_patterns":
		intent.GroupBy = "scenario_key"
		intent.SortBy = "hit_count"
	case "whitelist_rules":
		intent.GroupBy = "rule_name"
		intent.SortBy = "updated_at"
	default:
		intent.GroupBy = "event_id"
		intent.SortBy = "timestamp"
	}

	if containsAny(question, "报告", "report", "生成报告", "导出报告") {
		intent.OutputFormat = "report"
	}

	return intent
}

func detectQueryType(question string) string {
	switch {
	case containsAny(question, "白名单", "whitelist"):
		return "whitelist_rules"
	case containsAny(question, "误报库", "误报模式", "误报规则", "false positive pattern"):
		return "false_positive_patterns"
	case containsAny(question, "误报趋势", "false positive trend"):
		return "false_positive_trend"
	case containsAny(question, "agent 判定", "agent verdict", "判定", "置信度", "confidence"):
		return "agent_verdict_summary"
	case containsAny(question, "渠道", "浏览器", "邮箱", "网盘", "im", "wechat", "qq", "dingtalk", "lark", "channel", "browser", "mail"):
		return "top_channels"
	case containsAny(question, "高风险事件", "高危事件", "高风险告警", "高危告警", "high risk"):
		return "high_risk_events"
	case containsAny(question, "趋势", "trend"):
		return "risk_trend"
	case (containsAny(question, "哪个部门", "哪些部门", "department") && containsAny(question, "最多", "top", "排名", "rank", "most")) || containsAny(question, "部门外发最多"):
		return "top_departments"
	case containsAny(question, "哪些敏感文件", "访问了哪些敏感文件", "sensitive files"):
		return "user_sensitive_files"
	default:
		return "recent_alerts"
	}
}

func detectTimeRange(question string, now time.Time) model.TimeRange {
	start := now.AddDate(0, 0, -7)
	label := "last_7_days"

	switch {
	case containsAny(question, "最近一个月", "近30天", "last 30 days", "last month"):
		start = now.AddDate(0, -1, 0)
		label = "last_30_days"
	case containsAny(question, "本月", "this month"):
		start = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
		label = "this_month"
	case containsAny(question, "最近24小时", "近24小时", "last 24 hours"):
		start = now.Add(-24 * time.Hour)
		label = "last_24_hours"
	case containsAny(question, "最近7天", "近7天", "最近一周", "last 7 days", "last week"):
		start = now.AddDate(0, 0, -7)
		label = "last_7_days"
	}

	return model.TimeRange{
		Label:          label,
		StartTimestamp: start.Unix(),
		EndTimestamp:   now.Unix(),
	}
}

func detectFilters(question string) model.QueryFilters {
	filters := model.QueryFilters{}

	if containsAny(question, "敏感文件", "敏感告警", "高风险", "高危", "sensitive", "high risk") {
		v := true
		filters.Sensitive = &v
	}

	switch {
	case containsAny(question, "高风险", "高危", "high risk"):
		filters.RiskLevels = []string{"high", "critical"}
	case containsAny(question, "严重", "critical"):
		filters.RiskLevels = []string{"critical"}
	case containsAny(question, "中危", "medium"):
		filters.RiskLevels = []string{"medium"}
	case containsAny(question, "低危", "low risk", "low"):
		filters.RiskLevels = []string{"low"}
	}

	if matches := deptPattern.FindAllStringSubmatch(question, -1); len(matches) > 0 {
		departments := make([]string, 0, len(matches))
		for _, match := range matches {
			if len(match) > 1 {
				if candidate := normalizeDepartmentCandidate(match[1]); candidate != "" {
					departments = append(departments, candidate)
				}
			}
		}
		filters.DepartmentNames = dedupe(departments)
	}

	if match := userRangePattern.FindStringSubmatch(question); len(match) > 1 {
		filters.UserName = match[1]
	}

	if containsAny(question, "上传", "外发", "upload", "send", "exfiltrate") {
		filters.Operations = []string{"upload", "send"}
		filters.EventTypes = []string{"file_upload", "file_send"}
	}
	if containsAny(question, "访问", "读取", "access", "read", "open") && len(filters.Operations) == 0 {
		filters.Operations = []string{"open", "read"}
	}

	switch {
	case containsAny(question, "文档", "document", "doc", "pdf", "excel"):
		filters.FileCategories = []string{"office_doc"}
	case containsAny(question, "代码", "source code", "code"):
		filters.FileCategories = []string{"source_code"}
	case containsAny(question, "图片", "image", "photo"):
		filters.FileCategories = []string{"image"}
	case containsAny(question, "压缩包", "archive", "zip", "rar"):
		filters.FileCategories = []string{"archive"}
	}

	return filters
}

// normalizeLimit clamps the user-provided limit. Keep the upper bound in sync
// with config.Analysis.QueryMaxLimit (default 100) to avoid inconsistent caps.
func normalizeLimit(limit int) int {
	if limit <= 0 {
		return 20
	}
	if limit > 100 {
		return 100
	}
	return limit
}

func dedupe(items []string) []string {
	seen := map[string]struct{}{}
	var out []string
	for _, item := range items {
		if _, ok := seen[item]; ok {
			continue
		}
		seen[item] = struct{}{}
		out = append(out, item)
	}
	return out
}

func normalizeDepartmentCandidate(value string) string {
	candidate := strings.TrimSpace(value)
	for _, prefix := range []string{
		"最近一个月",
		"近30天",
		"最近30天",
		"最近7天",
		"近7天",
		"最近一周",
		"最近24小时",
		"近24小时",
		"本月",
	} {
		candidate = strings.TrimPrefix(candidate, prefix)
	}
	candidate = strings.TrimSpace(candidate)
	if candidate == "" || containsAny(candidate, "哪个", "哪些", "什么") {
		return ""
	}
	return candidate
}

func containsAny(question string, keywords ...string) bool {
	normalized := strings.ToLower(question)
	for _, keyword := range keywords {
		if strings.Contains(normalized, strings.ToLower(keyword)) {
			return true
		}
	}
	return false
}
