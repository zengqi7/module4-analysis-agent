package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"module4-analysis-agent/internal/config"
	"module4-analysis-agent/internal/model"
)

type openAICompatibleProvider struct {
	name       string
	baseURL    string
	model      string
	apiKey     string
	httpClient *http.Client
}

type chatCompletionRequest struct {
	Model       string              `json:"model"`
	Messages    []chatMessage       `json:"messages"`
	Temperature float64             `json:"temperature"`
	ResponseFmt *responseFormatSpec `json:"response_format,omitempty"`
}

type responseFormatSpec struct {
	Type string `json:"type"`
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatCompletionResponse struct {
	Choices []struct {
		Message chatMessage `json:"message"`
	} `json:"choices"`
}

func newOpenAICompatibleProvider(cfg config.LLMConfig) IntentProvider {
	timeout := time.Duration(cfg.TimeoutMS) * time.Millisecond
	return &openAICompatibleProvider{
		name:    strings.ToLower(strings.TrimSpace(cfg.Provider)),
		baseURL: strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/"),
		model:   strings.TrimSpace(cfg.Model),
		apiKey:  strings.TrimSpace(cfg.APIKey),
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

func (p *openAICompatibleProvider) Name() string {
	if p.name == "" {
		return "openai-compatible"
	}
	return p.name
}

func (p *openAICompatibleProvider) GenerateIntent(ctx context.Context, question string, fallback model.QueryIntent) (model.QueryIntent, error) {
	if p.baseURL == "" || p.model == "" {
		return fallback, fmt.Errorf("provider %s is not fully configured", p.Name())
	}

	payload := chatCompletionRequest{
		Model:       p.model,
		Temperature: 0,
		ResponseFmt: &responseFormatSpec{Type: "json_object"},
		Messages: []chatMessage{
			{
				Role: "system",
				Content: "You convert security analytics questions into JSON intent only. " +
					"Allowed query_type values: top_departments, top_channels, risk_trend, false_positive_trend, false_positive_patterns, high_risk_events, agent_verdict_summary, whitelist_rules, user_sensitive_files, recent_alerts.",
			},
			{
				Role:    "user",
				Content: buildIntentPrompt(question, fallback),
			},
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fallback, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return fallback, err
	}
	req.Header.Set("Content-Type", "application/json")
	if p.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+p.apiKey)
	}

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return fallback, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fallback, fmt.Errorf("provider status %d: %s", resp.StatusCode, string(raw))
	}

	var parsed chatCompletionResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return fallback, err
	}
	if len(parsed.Choices) == 0 {
		return fallback, fmt.Errorf("provider returned no choices")
	}

	return parseProviderIntent(parsed.Choices[0].Message.Content, fallback)
}

func buildIntentPrompt(question string, fallback model.QueryIntent) string {
	return fmt.Sprintf(`Return one JSON object only.
Question: %s
Fallback intent:
%s

Rules:
- Keep only supported query_type values.
- Keep limit within 1..100.
- Preserve time_range unless the question clearly asks for another range.
- Use Chinese names in filters exactly as they appear in the question.
- Do not add extra keys.`, question, prettyIntent(fallback))
}

func prettyIntent(intent model.QueryIntent) string {
	body, err := json.Marshal(intent)
	if err != nil {
		return "{}"
	}
	return string(body)
}
