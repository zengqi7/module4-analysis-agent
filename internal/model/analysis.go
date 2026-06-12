package model

import "time"

type QueryRequest struct {
	SessionID string `json:"session_id"`
	Question  string `json:"question"`
	Limit     int    `json:"limit,omitempty"`
	Role      string `json:"role,omitempty"`
}

type ReportRequest struct {
	SessionID string `json:"session_id"`
	Question  string `json:"question"`
	Limit     int    `json:"limit,omitempty"`
	Role      string `json:"role,omitempty"`
}

type AsyncReportAccepted struct {
	ReportID   int64  `json:"report_id"`
	SessionID  string `json:"session_id"`
	ReportType string `json:"report_type"`
	Status     string `json:"status"`
}

type QueryIntent struct {
	QueryType    string       `json:"query_type"`
	TimeRange    TimeRange    `json:"time_range"`
	Filters      QueryFilters `json:"filters"`
	GroupBy      string       `json:"group_by"`
	Metric       string       `json:"metric"`
	SortBy       string       `json:"sort_by"`
	SortOrder    string       `json:"sort_order"`
	Limit        int          `json:"limit"`
	OutputFormat string       `json:"output_format"`
}

type TimeRange struct {
	Label          string `json:"label"`
	StartTimestamp int64  `json:"start_timestamp"`
	EndTimestamp   int64  `json:"end_timestamp"`
}

type QueryFilters struct {
	Sensitive       *bool    `json:"sensitive,omitempty"`
	RiskLevels      []string `json:"risk_levels,omitempty"`
	DepartmentNames []string `json:"department_names,omitempty"`
	UserName        string   `json:"user_name,omitempty"`
	FileCategories  []string `json:"file_categories,omitempty"`
	Operations      []string `json:"operations,omitempty"`
	EventTypes      []string `json:"event_types,omitempty"`
}

type QueryResponse struct {
	SessionID      string           `json:"session_id"`
	Question       string           `json:"question"`
	Role           string           `json:"role"`
	IntentSource   string           `json:"intent_source"`
	Intent         QueryIntent      `json:"intent"`
	SQLPreview     string           `json:"sql_preview"`
	Summary        []string         `json:"summary"`
	Charts         []ChartSpec      `json:"charts,omitempty"`
	Table          []map[string]any `json:"table,omitempty"`
	ReportMarkdown string           `json:"report_markdown,omitempty"`
	ReportHTML     string           `json:"report_html,omitempty"`
	Pagination     Pagination       `json:"pagination"`
}

type ReportResponse struct {
	SessionID      string           `json:"session_id"`
	Question       string           `json:"question"`
	Role           string           `json:"role"`
	IntentSource   string           `json:"intent_source"`
	Intent         QueryIntent      `json:"intent"`
	SQLPreview     string           `json:"sql_preview"`
	Summary        []string         `json:"summary"`
	Charts         []ChartSpec      `json:"charts,omitempty"`
	Table          []map[string]any `json:"table,omitempty"`
	ReportMarkdown string           `json:"report_markdown"`
	ReportHTML     string           `json:"report_html"`
}

type Pagination struct {
	Total  int `json:"total"`
	Offset int `json:"offset"`
	Limit  int `json:"limit"`
}

type ChartSpec struct {
	Type  string         `json:"type"`
	Title string         `json:"title"`
	Data  map[string]any `json:"data"`
}

type AlertPreview struct {
	EventID         string  `json:"event_id"`
	HostID          string  `json:"host_id"`
	UserID          string  `json:"user_id"`
	Sensitive       bool    `json:"sensitive"`
	SensitiveType   string  `json:"sensitive_type"`
	RiskLevel       string  `json:"risk_level"`
	ProcessName     string  `json:"process_name"`
	Target          string  `json:"target"`
	Operation       string  `json:"operation"`
	EventType       string  `json:"event_type"`
	FileCategory    string  `json:"file_category"`
	ChannelType     string  `json:"channel_type"`
	AgentVerdict    string  `json:"agent_verdict"`
	AgentConfidence float64 `json:"agent_confidence"`
	Timestamp       int64   `json:"timestamp"`
}

type QueryResult struct {
	Rows       []map[string]any
	Total      int
	SQLPreview string
}

type SavedReport struct {
	ReportID         int64
	SessionID        string
	ReportType       string
	QueryText        string
	RequestedRole    string
	FiltersJSON      string
	ReportMarkdown   string
	ReportHTML       string
	ChartPayloadJSON string
	Status           string
	ErrorMessage     string
}

type ReportListItem struct {
	ReportID      int64     `json:"report_id"`
	SessionID     string    `json:"session_id"`
	ReportType    string    `json:"report_type"`
	QueryText     string    `json:"query_text"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
	RequestedRole string    `json:"-"`
}

type ReportDetail struct {
	ReportID         int64     `json:"report_id"`
	SessionID        string    `json:"session_id"`
	ReportType       string    `json:"report_type"`
	QueryText        string    `json:"query_text"`
	RequestedRole    string    `json:"-"`
	FiltersJSON      string    `json:"filters_json"`
	ReportMarkdown   string    `json:"report_markdown"`
	ReportHTML       string    `json:"report_html"`
	ChartPayloadJSON string    `json:"chart_payload_json"`
	Status           string    `json:"status"`
	ErrorMessage     string    `json:"error_message"`
	CreatedAt        time.Time `json:"created_at"`
}

type ReportListResponse struct {
	Items      []ReportListItem `json:"items"`
	Pagination Pagination       `json:"pagination"`
}

type ReportStatusResponse struct {
	ReportID     int64  `json:"report_id"`
	Status       string `json:"status"`
	Ready        bool   `json:"ready"`
	ErrorMessage string `json:"error_message,omitempty"`
}
