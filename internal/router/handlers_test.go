package router

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/cloudwego/hertz/pkg/common/ut"

	"module4-analysis-agent/internal/model"
)

type stubService struct{}
type hiddenReportService struct{}
type pendingReportService struct{}

func (stubService) Health(context.Context) error          { return nil }
func (hiddenReportService) Health(context.Context) error  { return nil }
func (pendingReportService) Health(context.Context) error { return nil }

func (stubService) Query(_ context.Context, sessionID, question string, limit int, role string) (model.QueryResponse, error) {
	return model.QueryResponse{
		SessionID:    sessionID,
		Question:     question,
		Role:         role,
		IntentSource: "rule",
		Intent: model.QueryIntent{
			QueryType: "recent_alerts",
			Limit:     limit,
		},
		Summary: []string{"ok"},
	}, nil
}

func (stubService) GenerateReport(_ context.Context, sessionID, question string, limit int, role string) (model.ReportResponse, error) {
	return model.ReportResponse{
		SessionID:      sessionID,
		Question:       question,
		Role:           role,
		IntentSource:   "rule",
		Intent:         model.QueryIntent{QueryType: "recent_alerts", Limit: limit},
		ReportMarkdown: "# report",
		ReportHTML:     "<html><body>report</body></html>",
	}, nil
}

func (stubService) GenerateReportAsync(_ context.Context, sessionID, question string, limit int, role string) (model.AsyncReportAccepted, error) {
	return model.AsyncReportAccepted{
		ReportID:   2,
		SessionID:  sessionID,
		ReportType: "recent_alerts",
		Status:     "queued",
	}, nil
}

func (stubService) GetReportStatus(_ context.Context, reportID int64, role string) (model.ReportStatusResponse, bool, error) {
	return model.ReportStatusResponse{
		ReportID:     reportID,
		Status:       "generated",
		Ready:        true,
		ErrorMessage: "",
	}, true, nil
}

func (stubService) ListReports(_ context.Context, sessionID string, limit int, role string) (model.ReportListResponse, error) {
	return model.ReportListResponse{
		Items: []model.ReportListItem{{
			ReportID:   1,
			SessionID:  sessionID,
			ReportType: "recent_alerts",
			QueryText:  "q",
			Status:     "generated",
			CreatedAt:  time.Unix(0, 0),
		}},
		Pagination: model.Pagination{Total: 1, Limit: limit},
	}, nil
}

func (stubService) GetReport(_ context.Context, reportID int64, role string) (model.ReportDetail, bool, error) {
	return model.ReportDetail{
		ReportID:       reportID,
		SessionID:      "s1",
		ReportType:     "recent_alerts",
		QueryText:      "q",
		ReportMarkdown: "# report",
		ReportHTML:     "<html><body>report</body></html>",
		Status:         "generated",
		CreatedAt:      time.Unix(0, 0),
	}, true, nil
}
func (stubService) DeleteReport(_ context.Context, reportID int64) (bool, error) {
	return reportID == 1, nil
}

func (hiddenReportService) Query(_ context.Context, sessionID, question string, limit int, role string) (model.QueryResponse, error) {
	return stubService{}.Query(context.Background(), sessionID, question, limit, role)
}
func (hiddenReportService) GenerateReport(_ context.Context, sessionID, question string, limit int, role string) (model.ReportResponse, error) {
	return stubService{}.GenerateReport(context.Background(), sessionID, question, limit, role)
}
func (hiddenReportService) GenerateReportAsync(_ context.Context, sessionID, question string, limit int, role string) (model.AsyncReportAccepted, error) {
	return stubService{}.GenerateReportAsync(context.Background(), sessionID, question, limit, role)
}
func (hiddenReportService) GetReportStatus(_ context.Context, reportID int64, role string) (model.ReportStatusResponse, bool, error) {
	return stubService{}.GetReportStatus(context.Background(), reportID, role)
}
func (hiddenReportService) ListReports(_ context.Context, sessionID string, limit int, role string) (model.ReportListResponse, error) {
	return stubService{}.ListReports(context.Background(), sessionID, limit, role)
}
func (hiddenReportService) GetReport(_ context.Context, reportID int64, role string) (model.ReportDetail, bool, error) {
	return model.ReportDetail{
		ReportID:       reportID,
		SessionID:      "s1",
		ReportType:     "recent_alerts",
		QueryText:      "",
		ReportMarkdown: "",
		ReportHTML:     "",
		Status:         "generated",
		CreatedAt:      time.Unix(0, 0),
	}, true, nil
}
func (hiddenReportService) DeleteReport(_ context.Context, reportID int64) (bool, error) {
	return stubService{}.DeleteReport(context.Background(), reportID)
}

func (pendingReportService) Query(_ context.Context, sessionID, question string, limit int, role string) (model.QueryResponse, error) {
	return stubService{}.Query(context.Background(), sessionID, question, limit, role)
}
func (pendingReportService) GenerateReport(_ context.Context, sessionID, question string, limit int, role string) (model.ReportResponse, error) {
	return stubService{}.GenerateReport(context.Background(), sessionID, question, limit, role)
}
func (pendingReportService) GenerateReportAsync(_ context.Context, sessionID, question string, limit int, role string) (model.AsyncReportAccepted, error) {
	return stubService{}.GenerateReportAsync(context.Background(), sessionID, question, limit, role)
}
func (pendingReportService) GetReportStatus(_ context.Context, reportID int64, role string) (model.ReportStatusResponse, bool, error) {
	return stubService{}.GetReportStatus(context.Background(), reportID, role)
}
func (pendingReportService) ListReports(_ context.Context, sessionID string, limit int, role string) (model.ReportListResponse, error) {
	return stubService{}.ListReports(context.Background(), sessionID, limit, role)
}
func (pendingReportService) GetReport(_ context.Context, reportID int64, role string) (model.ReportDetail, bool, error) {
	return model.ReportDetail{
		ReportID:       reportID,
		SessionID:      "s1",
		ReportType:     "recent_alerts",
		QueryText:      "q",
		ReportMarkdown: "# report",
		ReportHTML:     "<html><body>report</body></html>",
		Status:         "running",
		CreatedAt:      time.Unix(0, 0),
	}, true, nil
}
func (pendingReportService) DeleteReport(_ context.Context, reportID int64) (bool, error) {
	return stubService{}.DeleteReport(context.Background(), reportID)
}

func TestHandleAnalysisQuery(t *testing.T) {
	h := BuildWithOptions(":0", stubService{}, Options{AllowAnonymous: true})
	body := `{"session_id":"s1","question":"recent alerts","limit":10}`
	resp := ut.PerformRequest(h.Engine, "POST", "/api/analysis/query", &ut.Body{
		Body: strings.NewReader(body),
		Len:  len(body),
	}, ut.Header{Key: "Content-Type", Value: "application/json"})

	if resp.Code != 200 {
		t.Fatalf("expected 200, got %d", resp.Code)
	}
	if !strings.Contains(resp.Body.String(), `"intent_source":"rule"`) {
		t.Fatalf("expected intent_source in response")
	}
}

func TestHandleAsyncReport(t *testing.T) {
	h := BuildWithOptions(":0", stubService{}, Options{AllowAnonymous: true})
	body := `{"session_id":"s1","question":"recent alerts","limit":10}`
	resp := ut.PerformRequest(h.Engine, "POST", "/api/analysis/report/async", &ut.Body{
		Body: strings.NewReader(body),
		Len:  len(body),
	}, ut.Header{Key: "Content-Type", Value: "application/json"})
	if resp.Code != 202 {
		t.Fatalf("expected 202, got %d", resp.Code)
	}
	if !strings.Contains(resp.Body.String(), `"status":"queued"`) {
		t.Fatalf("expected queued async response")
	}
}

func TestHandleReportStatus(t *testing.T) {
	h := BuildWithOptions(":0", stubService{}, Options{AllowAnonymous: true})
	resp := ut.PerformRequest(h.Engine, "GET", "/api/analysis/reports/1/status", nil)
	if resp.Code != 200 {
		t.Fatalf("expected 200, got %d", resp.Code)
	}
	if !strings.Contains(resp.Body.String(), `"ready":true`) {
		t.Fatalf("expected ready status")
	}
}

func TestHandleReportStatusInvalidID(t *testing.T) {
	h := BuildWithOptions(":0", stubService{}, Options{AllowAnonymous: true})
	resp := ut.PerformRequest(h.Engine, "GET", "/api/analysis/reports/abc/status", nil)
	if resp.Code != 400 {
		t.Fatalf("expected 400, got %d", resp.Code)
	}
}

func TestHandleReportHistory(t *testing.T) {
	h := BuildWithOptions(":0", stubService{}, Options{AllowAnonymous: true})
	resp := ut.PerformRequest(h.Engine, "GET", "/api/analysis/reports?session_id=s1&limit=10", nil)
	if resp.Code != 200 {
		t.Fatalf("expected 200, got %d", resp.Code)
	}
	if !strings.Contains(resp.Body.String(), `"report_id":1`) {
		t.Fatalf("expected report list body")
	}
}

func TestHandleExportReportMarkdown(t *testing.T) {
	h := BuildWithOptions(":0", stubService{}, Options{AllowAnonymous: true})
	resp := ut.PerformRequest(h.Engine, "GET", "/api/analysis/reports/1/export?format=markdown", nil)
	if resp.Code != 200 {
		t.Fatalf("expected 200, got %d", resp.Code)
	}
	if !strings.Contains(resp.Body.String(), "# report") {
		t.Fatalf("expected markdown body")
	}
}

func TestHandleExportReportHTML(t *testing.T) {
	h := BuildWithOptions(":0", stubService{}, Options{AllowAnonymous: true})
	resp := ut.PerformRequest(h.Engine, "GET", "/api/analysis/reports/1/export?format=html", nil)
	if resp.Code != 200 {
		t.Fatalf("expected 200, got %d", resp.Code)
	}
	if !strings.Contains(resp.Body.String(), "<html><body>report</body></html>") {
		t.Fatalf("expected html body")
	}
}

func TestHandleExportReportHiddenContent(t *testing.T) {
	h := BuildWithOptions(":0", hiddenReportService{}, Options{AllowAnonymous: true})
	resp := ut.PerformRequest(h.Engine, "GET", "/api/analysis/reports/1/export?format=markdown", nil)
	if resp.Code != 403 {
		t.Fatalf("expected 403, got %d", resp.Code)
	}
}

func TestHandleExportReportNotReady(t *testing.T) {
	h := BuildWithOptions(":0", pendingReportService{}, Options{AllowAnonymous: true})
	resp := ut.PerformRequest(h.Engine, "GET", "/api/analysis/reports/1/export?format=markdown", nil)
	if resp.Code != 409 {
		t.Fatalf("expected 409, got %d", resp.Code)
	}
}

func TestAuthMiddleware(t *testing.T) {
	h := BuildWithOptions(":0", stubService{}, Options{AdminToken: "secret"})
	body := `{"session_id":"s1","question":"recent alerts"}`
	resp := ut.PerformRequest(h.Engine, "POST", "/api/analysis/query", &ut.Body{
		Body: strings.NewReader(body),
		Len:  len(body),
	}, ut.Header{Key: "Content-Type", Value: "application/json"})
	if resp.Code != 401 {
		t.Fatalf("expected 401, got %d", resp.Code)
	}
}

func TestAuthMiddlewareRejectsMissingConfigurationByDefault(t *testing.T) {
	h := BuildWithOptions(":0", stubService{}, Options{})
	body := `{"session_id":"s1","question":"recent alerts"}`
	resp := ut.PerformRequest(h.Engine, "POST", "/api/analysis/query", &ut.Body{
		Body: strings.NewReader(body),
		Len:  len(body),
	}, ut.Header{Key: "Content-Type", Value: "application/json"})
	if resp.Code != 503 {
		t.Fatalf("expected 503, got %d", resp.Code)
	}
}

func TestAuthMiddlewareAllowsAnonymousWhenEnabled(t *testing.T) {
	h := BuildWithOptions(":0", stubService{}, Options{AllowAnonymous: true})
	body := `{"session_id":"s1","question":"recent alerts"}`
	resp := ut.PerformRequest(h.Engine, "POST", "/api/analysis/query", &ut.Body{
		Body: strings.NewReader(body),
		Len:  len(body),
	}, ut.Header{Key: "Content-Type", Value: "application/json"})
	if resp.Code != 200 {
		t.Fatalf("expected 200, got %d", resp.Code)
	}
}

func TestAsyncReportUsesReportRateLimit(t *testing.T) {
	h := BuildWithOptions(":0", stubService{}, Options{
		AllowAnonymous: true,
		RateLimit: RateLimitOptions{
			QueryPerMinute:  10,
			ReportPerMinute: 1,
			ListPerMinute:   10,
		},
	})
	body := `{"session_id":"s1","question":"recent alerts","limit":10}`

	first := ut.PerformRequest(h.Engine, "POST", "/api/analysis/report/async", &ut.Body{
		Body: strings.NewReader(body),
		Len:  len(body),
	}, ut.Header{Key: "Content-Type", Value: "application/json"})
	if first.Code != 202 {
		t.Fatalf("expected first async report to pass, got %d", first.Code)
	}

	second := ut.PerformRequest(h.Engine, "POST", "/api/analysis/report/async", &ut.Body{
		Body: strings.NewReader(body),
		Len:  len(body),
	}, ut.Header{Key: "Content-Type", Value: "application/json"})
	if second.Code != 429 {
		t.Fatalf("expected second async report to be rate limited, got %d", second.Code)
	}
}

func TestHandleExportReportRejectsInvalidFormat(t *testing.T) {
	h := BuildWithOptions(":0", stubService{}, Options{AllowAnonymous: true})
	resp := ut.PerformRequest(h.Engine, "GET", "/api/analysis/reports/1/export?format=pdf", nil)
	if resp.Code != 400 {
		t.Fatalf("expected 400, got %d", resp.Code)
	}
}

func TestHandleDeleteReport(t *testing.T) {
	h := BuildWithOptions(":0", stubService{}, Options{AllowAnonymous: true})
	resp := ut.PerformRequest(h.Engine, "DELETE", "/api/analysis/reports/1", nil)
	if resp.Code != 200 {
		t.Fatalf("expected 200, got %d", resp.Code)
	}
	if !strings.Contains(resp.Body.String(), `"deleted":true`) {
		t.Fatalf("expected deleted confirmation")
	}
}
