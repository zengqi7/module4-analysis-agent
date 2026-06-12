package config

import "testing"

func TestValidateAppliesDefaults(t *testing.T) {
	cfg := Config{
		Server: ServerConfig{Port: 9091},
		Security: SecurityConfig{
			AdminToken: "test-token",
		},
		MySQL: MySQLConfig{
			Host:     "127.0.0.1",
			Port:     3306,
			User:     "root",
			Database: "dlp_agent",
		},
	}

	if err := validate(&cfg); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Analysis.ViewName != "vw_alert_logs_enriched" {
		t.Fatalf("expected default view name, got %s", cfg.Analysis.ViewName)
	}
	if cfg.LLM.TimeoutMS != 5000 {
		t.Fatalf("expected default llm timeout, got %d", cfg.LLM.TimeoutMS)
	}
	if cfg.Analysis.QueryTimeoutMS != 8000 {
		t.Fatalf("expected default analysis query timeout, got %d", cfg.Analysis.QueryTimeoutMS)
	}
	if cfg.RateLimit.ListPerMinute != 120 {
		t.Fatalf("expected default list limit, got %d", cfg.RateLimit.ListPerMinute)
	}
}

func TestValidateRejectsMissingAdminTokenInSecureMode(t *testing.T) {
	cfg := Config{
		Server: ServerConfig{Port: 9091},
		MySQL: MySQLConfig{
			Host:     "127.0.0.1",
			Port:     3306,
			User:     "root",
			Database: "dlp_agent",
		},
	}

	if err := validate(&cfg); err == nil {
		t.Fatalf("expected missing admin token to be rejected")
	}
}

func TestValidateAllowsAnonymousMode(t *testing.T) {
	cfg := Config{
		Server: ServerConfig{Port: 9091},
		Security: SecurityConfig{
			AllowAnonymous: true,
		},
		MySQL: MySQLConfig{
			Host:     "127.0.0.1",
			Port:     3306,
			User:     "root",
			Database: "dlp_agent",
		},
	}

	if err := validate(&cfg); err != nil {
		t.Fatalf("expected anonymous mode config to pass, got %v", err)
	}
}
