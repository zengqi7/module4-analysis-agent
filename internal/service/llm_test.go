package service

import (
	"context"
	"errors"
	"testing"

	"module4-analysis-agent/internal/config"
	"module4-analysis-agent/internal/model"
)

type stubIntentProvider struct {
	name   string
	intent model.QueryIntent
	err    error
}

func (s stubIntentProvider) Name() string {
	if s.name == "" {
		return "stub"
	}
	return s.name
}

func (s stubIntentProvider) GenerateIntent(_ context.Context, _ string, fallback model.QueryIntent) (model.QueryIntent, error) {
	if s.err != nil {
		return fallback, s.err
	}
	return s.intent, nil
}

func TestResolveIntentFallsBackToRule(t *testing.T) {
	intent, source, err := resolveIntent(context.Background(), stubIntentProvider{err: errors.New("boom")}, "请生成最近告警分析", 15)
	if err == nil {
		t.Fatalf("expected provider error")
	}
	if source != "rule_fallback" {
		t.Fatalf("expected rule_fallback, got %s", source)
	}
	if intent.QueryType == "" {
		t.Fatalf("expected fallback rule intent")
	}
}

func TestResolveIntentUsesProvider(t *testing.T) {
	intent, source, err := resolveIntent(context.Background(), stubIntentProvider{
		name: "ark",
		intent: model.QueryIntent{
			QueryType:    "top_channels",
			GroupBy:      "channel_type",
			Metric:       "event_count",
			SortBy:       "event_count",
			SortOrder:    "desc",
			Limit:        12,
			OutputFormat: "json",
			TimeRange: model.TimeRange{
				Label:          "last_7_days",
				StartTimestamp: 1,
				EndTimestamp:   2,
			},
		},
	}, "请生成最近外发渠道分析", 15)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if source != "ark" {
		t.Fatalf("expected ark, got %s", source)
	}
	if intent.QueryType != "top_channels" {
		t.Fatalf("expected top_channels, got %s", intent.QueryType)
	}
}

func TestParseProviderIntentRejectsUnknownQueryType(t *testing.T) {
	_, err := parseProviderIntent(`{"query_type":"drop_table","time_range":{"label":"x","start_timestamp":1,"end_timestamp":2}}`, model.QueryIntent{})
	if err == nil {
		t.Fatalf("expected validation error")
	}
}

func TestNewIntentProviderSwitchesByConfig(t *testing.T) {
	noopProvider := newIntentProvider(config.LLMConfig{Provider: "noop"})
	if noopProvider.Name() != "noop" {
		t.Fatalf("expected noop provider, got %s", noopProvider.Name())
	}

	openProvider := newIntentProvider(config.LLMConfig{
		Provider:  "ark",
		BaseURL:   "https://example.com/v1",
		Model:     "demo-model",
		APIKey:    "token",
		TimeoutMS: 1500,
	})
	if openProvider.Name() != "ark" {
		t.Fatalf("expected ark provider, got %s", openProvider.Name())
	}
}
