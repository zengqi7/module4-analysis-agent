package service

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"module4-analysis-agent/internal/config"
	"module4-analysis-agent/internal/model"
)

type analysisStoreStub struct {
	saveReportFn   func(context.Context, model.SavedReport) (int64, error)
	updateReportFn func(context.Context, model.SavedReport) error
	deleteReportFn func(context.Context, int64) (bool, error)
	queryByIntent  func(context.Context, model.QueryIntent) (model.QueryResult, error)
	getReportFn    func(context.Context, int64) (model.ReportDetail, bool, error)
}

func (s *analysisStoreStub) Ping(context.Context) error { return nil }
func (s *analysisStoreStub) LoadPreview(context.Context, int) ([]model.AlertPreview, error) {
	return nil, nil
}
func (s *analysisStoreStub) QueryByIntent(ctx context.Context, intent model.QueryIntent) (model.QueryResult, error) {
	if s.queryByIntent != nil {
		return s.queryByIntent(ctx, intent)
	}
	return model.QueryResult{}, nil
}
func (s *analysisStoreStub) SaveReport(ctx context.Context, report model.SavedReport) (int64, error) {
	if s.saveReportFn != nil {
		return s.saveReportFn(ctx, report)
	}
	return 1, nil
}
func (s *analysisStoreStub) UpdateReport(ctx context.Context, report model.SavedReport) error {
	if s.updateReportFn != nil {
		return s.updateReportFn(ctx, report)
	}
	return nil
}
func (s *analysisStoreStub) DeleteReport(ctx context.Context, reportID int64) (bool, error) {
	if s.deleteReportFn != nil {
		return s.deleteReportFn(ctx, reportID)
	}
	return true, nil
}
func (s *analysisStoreStub) ListReports(context.Context, string, int) ([]model.ReportListItem, int, error) {
	return nil, 0, nil
}
func (s *analysisStoreStub) GetReport(ctx context.Context, reportID int64) (model.ReportDetail, bool, error) {
	if s.getReportFn != nil {
		return s.getReportFn(ctx, reportID)
	}
	return model.ReportDetail{}, false, nil
}

func newAnalysisServiceForTest(store AnalysisStore) *AnalysisService {
	cfg := config.Config{}
	cfg.Analysis.QueryMaxLimit = 100
	cfg.Analysis.ReportAsyncThreshold = 10
	return NewAnalysisService(store, cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func TestGenerateReportAsyncDoesNotInsertDuplicateRecord(t *testing.T) {
	saveCalls := 0
	updateCalls := 0
	store := &analysisStoreStub{
		saveReportFn: func(_ context.Context, report model.SavedReport) (int64, error) {
			saveCalls++
			if saveCalls > 1 {
				t.Fatalf("expected async flow to insert exactly one report row, got %d", saveCalls)
			}
			if report.Status != "queued" {
				t.Fatalf("expected queued status on initial insert, got %s", report.Status)
			}
			if report.RequestedRole != "analyst" {
				t.Fatalf("expected requested role analyst, got %s", report.RequestedRole)
			}
			return 42, nil
		},
		updateReportFn: func(_ context.Context, report model.SavedReport) error {
			updateCalls++
			if report.ReportID != 42 {
				t.Fatalf("expected report id 42, got %d", report.ReportID)
			}
			return nil
		},
		queryByIntent: func(_ context.Context, intent model.QueryIntent) (model.QueryResult, error) {
			return model.QueryResult{
				Rows:       []map[string]any{{"department_name": "finance", "event_count": 5}},
				Total:      1,
				SQLPreview: "SELECT 1",
			}, nil
		},
	}

	svc := newAnalysisServiceForTest(store)
	svc.intentProvider = analysisIntentProviderStub{
		intent: model.QueryIntent{
			QueryType:    "top_departments",
			Limit:        10,
			OutputFormat: "report",
			TimeRange:    model.TimeRange{Label: "last_7_days"},
		},
	}

	accepted, err := svc.GenerateReportAsync(context.Background(), "s1", "question", 10, "analyst")
	if err != nil {
		t.Fatalf("GenerateReportAsync returned error: %v", err)
	}
	if accepted.ReportID != 42 {
		t.Fatalf("expected report id 42, got %d", accepted.ReportID)
	}

	intent := model.QueryIntent{
		QueryType:    "top_departments",
		Limit:        10,
		OutputFormat: "report",
		TimeRange:    model.TimeRange{Label: "last_7_days"},
	}
	svc.runAsyncReport(accepted.ReportID, "s1", "question", "analyst", intent, "stub")

	if saveCalls != 1 {
		t.Fatalf("expected one insert call, got %d", saveCalls)
	}
	if updateCalls < 2 {
		t.Fatalf("expected running + generated updates, got %d", updateCalls)
	}
}

func TestGetReportStatusIncludesFailureMessage(t *testing.T) {
	store := &analysisStoreStub{
		getReportFn: func(_ context.Context, reportID int64) (model.ReportDetail, bool, error) {
			return model.ReportDetail{
				ReportID:     reportID,
				Status:       "failed",
				ErrorMessage: "provider timeout",
			}, true, nil
		},
	}

	svc := newAnalysisServiceForTest(store)
	status, found, err := svc.GetReportStatus(context.Background(), 99, "analyst")
	if err != nil {
		t.Fatalf("GetReportStatus returned error: %v", err)
	}
	if !found {
		t.Fatalf("expected report to be found")
	}
	if status.Ready {
		t.Fatalf("failed report should not be ready")
	}
	if status.ErrorMessage != "provider timeout" {
		t.Fatalf("expected error message to be preserved")
	}
}

func TestGenerateReportPropagatesStoreInsertError(t *testing.T) {
	store := &analysisStoreStub{
		saveReportFn: func(_ context.Context, report model.SavedReport) (int64, error) {
			return 0, errors.New("insert failed")
		},
		queryByIntent: func(_ context.Context, intent model.QueryIntent) (model.QueryResult, error) {
			return model.QueryResult{
				Rows:       []map[string]any{{"channel_type": "browser", "event_count": 2}},
				Total:      1,
				SQLPreview: "SELECT 1",
			}, nil
		},
	}

	svc := newAnalysisServiceForTest(store)
	svc.intentProvider = analysisIntentProviderStub{
		intent: model.QueryIntent{
			QueryType:    "top_channels",
			Limit:        10,
			OutputFormat: "report",
			TimeRange:    model.TimeRange{Label: "last_7_days"},
		},
	}

	resp, err := svc.GenerateReport(context.Background(), "s1", "question", 10, "analyst")
	if err != nil {
		t.Fatalf("GenerateReport should still return report payload when persistence fails: %v", err)
	}
	if resp.ReportMarkdown == "" {
		t.Fatalf("expected generated markdown payload")
	}
}

func TestShutdownMarksCanceledAsyncReportsFailed(t *testing.T) {
	updateCalls := []model.SavedReport{}
	blocked := make(chan struct{})
	store := &analysisStoreStub{
		saveReportFn: func(_ context.Context, report model.SavedReport) (int64, error) {
			return 77, nil
		},
		updateReportFn: func(_ context.Context, report model.SavedReport) error {
			updateCalls = append(updateCalls, report)
			return nil
		},
		queryByIntent: func(ctx context.Context, intent model.QueryIntent) (model.QueryResult, error) {
			close(blocked)
			<-ctx.Done()
			return model.QueryResult{}, ctx.Err()
		},
	}

	svc := newAnalysisServiceForTest(store)
	svc.intentProvider = analysisIntentProviderStub{
		intent: model.QueryIntent{
			QueryType:    "top_departments",
			Limit:        10,
			OutputFormat: "report",
			TimeRange:    model.TimeRange{Label: "last_7_days"},
		},
	}

	if _, err := svc.GenerateReportAsync(context.Background(), "s1", "question", 10, "analyst"); err != nil {
		t.Fatalf("GenerateReportAsync returned error: %v", err)
	}

	<-blocked

	shutdownCtx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := svc.Shutdown(shutdownCtx); err != nil {
		t.Fatalf("Shutdown returned error: %v", err)
	}

	foundFailed := false
	for _, call := range updateCalls {
		if call.Status == "failed" && strings.Contains(call.ErrorMessage, "shutdown") {
			foundFailed = true
			break
		}
	}
	if !foundFailed {
		t.Fatalf("expected canceled async report to be marked failed, got %#v", updateCalls)
	}
}

type analysisIntentProviderStub struct {
	intent model.QueryIntent
	err    error
}

func (s analysisIntentProviderStub) GenerateIntent(context.Context, string, model.QueryIntent) (model.QueryIntent, error) {
	return s.intent, s.err
}

func (s analysisIntentProviderStub) Name() string {
	return "stub"
}
