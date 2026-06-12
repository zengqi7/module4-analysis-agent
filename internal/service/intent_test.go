package service

import "testing"

func TestBuildIntentTopDepartments(t *testing.T) {
	intent := buildIntent("最近7天哪个部门敏感文件外发最多？", 0)
	if intent.QueryType != "top_departments" {
		t.Fatalf("expected top_departments, got %s", intent.QueryType)
	}
	if intent.Filters.Sensitive == nil || !*intent.Filters.Sensitive {
		t.Fatalf("expected sensitive filter to be true")
	}
	if intent.TimeRange.Label != "last_7_days" {
		t.Fatalf("expected last_7_days, got %s", intent.TimeRange.Label)
	}
	if len(intent.Filters.DepartmentNames) != 0 {
		t.Fatalf("expected no explicit department filter, got %v", intent.Filters.DepartmentNames)
	}
}

func TestBuildIntentUserSensitiveFiles(t *testing.T) {
	intent := buildIntent("张三最近一个月访问了哪些敏感文件？", 50)
	if intent.QueryType != "user_sensitive_files" {
		t.Fatalf("expected user_sensitive_files, got %s", intent.QueryType)
	}
	if intent.Filters.UserName != "张三" {
		t.Fatalf("expected 张三, got %s", intent.Filters.UserName)
	}
	if intent.Limit != 50 {
		t.Fatalf("expected limit 50, got %d", intent.Limit)
	}
}

func TestBuildIntentWhitelistRules(t *testing.T) {
	intent := buildIntent("查看当前白名单规则", 0)
	if intent.QueryType != "whitelist_rules" {
		t.Fatalf("expected whitelist_rules, got %s", intent.QueryType)
	}
}

func TestBuildIntentAgentVerdictSummary(t *testing.T) {
	intent := buildIntent("最近一个月 Agent 判定和置信度分布", 0)
	if intent.QueryType != "agent_verdict_summary" {
		t.Fatalf("expected agent_verdict_summary, got %s", intent.QueryType)
	}
	if intent.TimeRange.Label != "last_30_days" {
		t.Fatalf("expected last_30_days, got %s", intent.TimeRange.Label)
	}
}

func TestBuildIntentEnglishPrompt(t *testing.T) {
	intent := buildIntent("Which department sent the most sensitive files in the last 7 days?", 0)
	if intent.QueryType != "top_departments" {
		t.Fatalf("expected top_departments, got %s", intent.QueryType)
	}
	if intent.Filters.Sensitive == nil || !*intent.Filters.Sensitive {
		t.Fatalf("expected sensitive filter to be true")
	}
}

func TestBuildIntentKeepsExplicitDepartmentFilter(t *testing.T) {
	intent := buildIntent("最近7天财务部门敏感文件外发趋势", 20)
	if len(intent.Filters.DepartmentNames) != 1 || intent.Filters.DepartmentNames[0] != "财务" {
		t.Fatalf("expected 财务 department filter, got %v", intent.Filters.DepartmentNames)
	}
}
