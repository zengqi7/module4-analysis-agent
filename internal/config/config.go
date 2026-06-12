package config

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server    ServerConfig    `yaml:"server"`
	Security  SecurityConfig  `yaml:"security"`
	MySQL     MySQLConfig     `yaml:"mysql"`
	Analysis  AnalysisConfig  `yaml:"analysis"`
	LLM       LLMConfig       `yaml:"llm"`
	RateLimit RateLimitConfig `yaml:"rate_limit"`
}

type ServerConfig struct {
	Port int `yaml:"port"`
}

type SecurityConfig struct {
	AdminToken     string `yaml:"admin_token"`
	AllowAnonymous bool   `yaml:"allow_anonymous"`
}

type MySQLConfig struct {
	Host       string `yaml:"host"`
	Port       int    `yaml:"port"`
	User       string `yaml:"user"`
	Password   string `yaml:"password"`
	Database   string `yaml:"database"`
	CreateView bool   `yaml:"create_view"`
}

type AnalysisConfig struct {
	QueryMaxLimit        int    `yaml:"query_max_limit"`
	QueryMaxRangeDays    int    `yaml:"query_max_range_days"`
	QueryTimeoutMS       int    `yaml:"query_timeout_ms"`
	ReportAsyncThreshold int    `yaml:"report_async_threshold_ms"`
	SchemaMode           string `yaml:"schema_mode"`
	ViewName             string `yaml:"view_name"`
}

type LLMConfig struct {
	Provider  string `yaml:"provider"`
	BaseURL   string `yaml:"base_url"`
	Model     string `yaml:"model"`
	APIKey    string `yaml:"api_key"`
	TimeoutMS int    `yaml:"timeout_ms"`
}

type RateLimitConfig struct {
	QueryPerMinute  int `yaml:"query_per_minute"`
	ReportPerMinute int `yaml:"report_per_minute"`
	ListPerMinute   int `yaml:"list_per_minute"`
}

func Load(path string) (Config, error) {
	var cfg Config
	content, err := os.ReadFile(path)
	if err != nil {
		return cfg, fmt.Errorf("read config: %w", err)
	}
	if err := yaml.Unmarshal(content, &cfg); err != nil {
		return cfg, fmt.Errorf("parse config: %w", err)
	}
	applyEnvOverrides(&cfg)
	if err := validate(&cfg); err != nil {
		return cfg, err
	}
	return cfg, nil
}

func applyEnvOverrides(cfg *Config) {
	if value := getenvInt("ANALYSIS_SERVER_PORT"); value > 0 {
		cfg.Server.Port = value
	}
	if value := os.Getenv("ANALYSIS_ADMIN_TOKEN"); value != "" {
		cfg.Security.AdminToken = value
	}
	if value, ok := getenvBool("ANALYSIS_ALLOW_ANONYMOUS"); ok {
		cfg.Security.AllowAnonymous = value
	}
	if value := os.Getenv("MYSQL_HOST"); value != "" {
		cfg.MySQL.Host = value
	}
	if value := getenvInt("MYSQL_PORT"); value > 0 {
		cfg.MySQL.Port = value
	}
	if value := os.Getenv("MYSQL_USER"); value != "" {
		cfg.MySQL.User = value
	}
	if value := os.Getenv("MYSQL_PASSWORD"); value != "" {
		cfg.MySQL.Password = value
	}
	if value := os.Getenv("MYSQL_DATABASE"); value != "" {
		cfg.MySQL.Database = value
	}
	if value := os.Getenv("LLM_PROVIDER"); value != "" {
		cfg.LLM.Provider = value
	}
	if value := os.Getenv("LLM_BASE_URL"); value != "" {
		cfg.LLM.BaseURL = value
	}
	if value := os.Getenv("LLM_MODEL"); value != "" {
		cfg.LLM.Model = value
	}
	if value := os.Getenv("LLM_API_KEY"); value != "" {
		cfg.LLM.APIKey = value
	}
	if value := getenvInt("LLM_TIMEOUT_MS"); value > 0 {
		cfg.LLM.TimeoutMS = value
	}
	if value := getenvInt("QUERY_MAX_LIMIT"); value > 0 {
		cfg.Analysis.QueryMaxLimit = value
	}
	if value := getenvInt("QUERY_MAX_RANGE_DAYS"); value > 0 {
		cfg.Analysis.QueryMaxRangeDays = value
	}
	if value := getenvInt("ANALYSIS_QUERY_TIMEOUT_MS"); value > 0 {
		cfg.Analysis.QueryTimeoutMS = value
	}
	if value := getenvInt("REPORT_ASYNC_THRESHOLD_MS"); value > 0 {
		cfg.Analysis.ReportAsyncThreshold = value
	}
	if value := os.Getenv("ANALYSIS_SCHEMA_MODE"); value != "" {
		cfg.Analysis.SchemaMode = value
	}
	if value := os.Getenv("ANALYSIS_VIEW_NAME"); value != "" {
		cfg.Analysis.ViewName = value
	}
}

func validate(cfg *Config) error {
	if cfg.Server.Port <= 0 {
		return fmt.Errorf("server.port must be greater than 0")
	}
	if !cfg.Security.AllowAnonymous && cfg.Security.AdminToken == "" {
		return fmt.Errorf("security.admin_token is required unless security.allow_anonymous is true")
	}
	if cfg.MySQL.Host == "" || cfg.MySQL.Port <= 0 || cfg.MySQL.User == "" || cfg.MySQL.Database == "" {
		return fmt.Errorf("mysql config is incomplete")
	}
	if cfg.Analysis.QueryMaxLimit <= 0 {
		cfg.Analysis.QueryMaxLimit = 100
	}
	if cfg.Analysis.QueryMaxRangeDays <= 0 {
		cfg.Analysis.QueryMaxRangeDays = 31
	}
	if cfg.Analysis.QueryTimeoutMS <= 0 {
		cfg.Analysis.QueryTimeoutMS = 8000
	}
	if cfg.Analysis.ReportAsyncThreshold <= 0 {
		cfg.Analysis.ReportAsyncThreshold = 3000
	}
	if cfg.Analysis.SchemaMode == "" {
		cfg.Analysis.SchemaMode = "view"
	}
	if cfg.Analysis.ViewName == "" {
		cfg.Analysis.ViewName = "vw_alert_logs_enriched"
	}
	if cfg.RateLimit.QueryPerMinute <= 0 {
		cfg.RateLimit.QueryPerMinute = 60
	}
	if cfg.RateLimit.ReportPerMinute <= 0 {
		cfg.RateLimit.ReportPerMinute = 20
	}
	if cfg.RateLimit.ListPerMinute <= 0 {
		cfg.RateLimit.ListPerMinute = 120
	}
	if cfg.LLM.TimeoutMS <= 0 {
		cfg.LLM.TimeoutMS = 5000
	}
	return nil
}

func getenvInt(key string) int {
	value := os.Getenv(key)
	if value == "" {
		return 0
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		slog.Warn("failed to parse env var as integer, ignoring", "key", key, "value", value)
		return 0
	}
	return parsed
}

func getenvBool(key string) (bool, bool) {
	value := os.Getenv(key)
	if value == "" {
		return false, false
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		slog.Warn("failed to parse env var as boolean, ignoring", "key", key, "value", value)
		return false, false
	}
	return parsed, true
}
