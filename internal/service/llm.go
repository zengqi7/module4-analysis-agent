package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"module4-analysis-agent/internal/config"
	"module4-analysis-agent/internal/model"
)

type IntentProvider interface {
	Name() string
	GenerateIntent(ctx context.Context, question string, fallback model.QueryIntent) (model.QueryIntent, error)
}

type noopIntentProvider struct{}

func (noopIntentProvider) Name() string {
	return "noop"
}

func (noopIntentProvider) GenerateIntent(_ context.Context, _ string, fallback model.QueryIntent) (model.QueryIntent, error) {
	return fallback, nil
}

func newIntentProvider(cfg config.LLMConfig) IntentProvider {
	provider := strings.ToLower(strings.TrimSpace(cfg.Provider))
	switch provider {
	case "", "disabled", "off", "none", "noop":
		return noopIntentProvider{}
	default:
		return newOpenAICompatibleProvider(cfg)
	}
}

func shouldUseProvider(question string, fallback model.QueryIntent) bool {
	if containsAny(question, "请生成", "帮我分析", "综合分析", "generate", "analyze", "analysis summary") {
		return true
	}
	if fallback.QueryType == "recent_alerts" {
		return true
	}
	return false
}

func mergeIntent(base, fromProvider model.QueryIntent) model.QueryIntent {
	merged := base

	if fromProvider.QueryType != "" {
		merged.QueryType = fromProvider.QueryType
	}
	if fromProvider.GroupBy != "" {
		merged.GroupBy = fromProvider.GroupBy
	}
	if fromProvider.Metric != "" {
		merged.Metric = fromProvider.Metric
	}
	if fromProvider.SortBy != "" {
		merged.SortBy = fromProvider.SortBy
	}
	if fromProvider.SortOrder != "" {
		merged.SortOrder = fromProvider.SortOrder
	}
	if fromProvider.OutputFormat != "" {
		merged.OutputFormat = fromProvider.OutputFormat
	}
	if fromProvider.Limit > 0 {
		merged.Limit = normalizeLimit(fromProvider.Limit)
	}
	if fromProvider.TimeRange.Label != "" {
		merged.TimeRange = fromProvider.TimeRange
	}

	if fromProvider.Filters.Sensitive != nil {
		merged.Filters.Sensitive = fromProvider.Filters.Sensitive
	}
	if len(fromProvider.Filters.RiskLevels) > 0 {
		merged.Filters.RiskLevels = fromProvider.Filters.RiskLevels
	}
	if len(fromProvider.Filters.DepartmentNames) > 0 {
		merged.Filters.DepartmentNames = fromProvider.Filters.DepartmentNames
	}
	if fromProvider.Filters.UserName != "" {
		merged.Filters.UserName = fromProvider.Filters.UserName
	}
	if len(fromProvider.Filters.FileCategories) > 0 {
		merged.Filters.FileCategories = fromProvider.Filters.FileCategories
	}
	if len(fromProvider.Filters.Operations) > 0 {
		merged.Filters.Operations = fromProvider.Filters.Operations
	}
	if len(fromProvider.Filters.EventTypes) > 0 {
		merged.Filters.EventTypes = fromProvider.Filters.EventTypes
	}

	return merged
}

func resolveIntent(ctx context.Context, provider IntentProvider, question string, limit int) (model.QueryIntent, string, error) {
	ruleIntent := buildIntent(question, limit)
	if provider == nil || !shouldUseProvider(question, ruleIntent) {
		return ruleIntent, "rule", nil
	}

	providerIntent, err := provider.GenerateIntent(ctx, question, ruleIntent)
	if err != nil {
		return ruleIntent, "rule_fallback", err
	}
	return mergeIntent(ruleIntent, providerIntent), provider.Name(), nil
}

func validateProviderIntent(intent *model.QueryIntent, fallback model.QueryIntent) error {
	allowed := map[string]struct{}{
		"top_departments":         {},
		"top_channels":            {},
		"risk_trend":              {},
		"false_positive_trend":    {},
		"false_positive_patterns": {},
		"high_risk_events":        {},
		"agent_verdict_summary":   {},
		"whitelist_rules":         {},
		"user_sensitive_files":    {},
		"recent_alerts":           {},
	}

	if intent.QueryType == "" {
		return errors.New("empty query_type")
	}
	if _, ok := allowed[intent.QueryType]; !ok {
		return fmt.Errorf("unsupported query_type: %s", intent.QueryType)
	}
	if intent.TimeRange.StartTimestamp <= 0 || intent.TimeRange.EndTimestamp <= 0 || intent.TimeRange.EndTimestamp < intent.TimeRange.StartTimestamp {
		intent.TimeRange = fallback.TimeRange
	}
	intent.Limit = normalizeLimit(intent.Limit)
	if intent.OutputFormat == "" {
		intent.OutputFormat = fallback.OutputFormat
	}
	if intent.SortOrder == "" {
		intent.SortOrder = fallback.SortOrder
	}
	if intent.SortBy == "" {
		intent.SortBy = fallback.SortBy
	}
	if intent.GroupBy == "" {
		intent.GroupBy = fallback.GroupBy
	}
	if intent.Metric == "" {
		intent.Metric = fallback.Metric
	}
	return nil
}

func parseProviderIntent(content string, fallback model.QueryIntent) (model.QueryIntent, error) {
	var intent model.QueryIntent
	decoder := json.NewDecoder(strings.NewReader(content))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&intent); err != nil {
		return model.QueryIntent{}, err
	}
	if err := validateProviderIntent(&intent, fallback); err != nil {
		return model.QueryIntent{}, err
	}
	return intent, nil
}
