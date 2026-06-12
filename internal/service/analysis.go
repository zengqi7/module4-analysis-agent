package service

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"sync"
	"time"

	"module4-analysis-agent/internal/config"
	"module4-analysis-agent/internal/model"
)

type AnalysisStore interface {
	Ping(ctx context.Context) error
	LoadPreview(ctx context.Context, limit int) ([]model.AlertPreview, error)
	QueryByIntent(ctx context.Context, intent model.QueryIntent) (model.QueryResult, error)
	SaveReport(ctx context.Context, report model.SavedReport) (int64, error)
	UpdateReport(ctx context.Context, report model.SavedReport) error
	DeleteReport(ctx context.Context, reportID int64) (bool, error)
	ListReports(ctx context.Context, sessionID string, limit int) ([]model.ReportListItem, int, error)
	GetReport(ctx context.Context, reportID int64) (model.ReportDetail, bool, error)
}

type AnalysisService struct {
	store          AnalysisStore
	config         config.Config
	logger         *slog.Logger
	intentProvider IntentProvider
	asyncCtx       context.Context
	asyncCancel    context.CancelFunc
	asyncWG        sync.WaitGroup
	activeMu       sync.Mutex
	activeReports  map[int64]struct{}
}

func NewAnalysisService(store AnalysisStore, cfg config.Config, logger *slog.Logger) *AnalysisService {
	asyncCtx, asyncCancel := context.WithCancel(context.Background())
	return &AnalysisService{
		store:          store,
		config:         cfg,
		logger:         logger,
		intentProvider: newIntentProvider(cfg.LLM),
		asyncCtx:       asyncCtx,
		asyncCancel:    asyncCancel,
		activeReports:  map[int64]struct{}{},
	}
}

func (s *AnalysisService) Health(ctx context.Context) error {
	return s.store.Ping(ctx)
}

func (s *AnalysisService) Query(ctx context.Context, sessionID, question string, limit int, role string) (model.QueryResponse, error) {
	role = normalizeRole(role)

	intent, source, intentErr := resolveIntent(ctx, s.intentProvider, question, limit)
	if intentErr != nil && s.logger != nil {
		s.logger.Warn("resolve intent fallback", "error", intentErr, "provider", s.intentProvider.Name())
	}

	return s.queryWithIntent(ctx, sessionID, question, role, intent, source)
}

func (s *AnalysisService) queryWithIntent(ctx context.Context, sessionID, question, role string, intent model.QueryIntent, source string) (model.QueryResponse, error) {
	result, err := s.store.QueryByIntent(ctx, intent)
	if err != nil {
		if s.logger != nil {
			s.logger.Warn("query by intent failed",
				"query_type", intent.QueryType,
				"session_id", sessionID,
				"role", role,
				"intent_source", source,
				"error", err,
			)
		}
		return model.QueryResponse{}, err
	}

	maskedRows := maskRowsForRole(result.Rows, role)
	summary := buildSummary(intent, maskedRows, role)
	charts := buildCharts(intent, maskedRows)
	reportMarkdown := ""
	reportHTML := ""
	if intent.OutputFormat == "report" {
		reportMarkdown = buildReportMarkdown(intent, summary, maskedRows)
		reportHTML = buildReportHTML(intent, summary, maskedRows, charts)
	}

	return model.QueryResponse{
		SessionID:      sessionID,
		Question:       question,
		Role:           role,
		IntentSource:   source,
		Intent:         intent,
		SQLPreview:     result.SQLPreview,
		Summary:        summary,
		Charts:         charts,
		Table:          maskedRows,
		ReportMarkdown: reportMarkdown,
		ReportHTML:     reportHTML,
		Pagination: model.Pagination{
			Total:  result.Total,
			Offset: 0,
			Limit:  intent.Limit,
		},
	}, nil
}

func (s *AnalysisService) GenerateReport(ctx context.Context, sessionID, question string, limit int, role string) (model.ReportResponse, error) {
	role = normalizeRole(role)
	intent, source, intentErr := resolveIntent(ctx, s.intentProvider, question, limit)
	if intentErr != nil && s.logger != nil {
		s.logger.Warn("resolve intent fallback", "error", intentErr, "provider", s.intentProvider.Name())
	}

	resp, savedReport, err := s.buildReport(ctx, sessionID, question, role, intent, source)
	if err != nil {
		return model.ReportResponse{}, err
	}

	reportID, err := s.store.SaveReport(ctx, savedReport)
	if err != nil && s.logger != nil {
		s.logger.Warn("save report failed", "error", err)
	}

	if s.logger != nil {
		s.logger.Info("report generated", "report_id", reportID, "role", resp.Role, "query_type", resp.Intent.QueryType)
	}

	return model.ReportResponse{
		SessionID:      resp.SessionID,
		Question:       resp.Question,
		Role:           resp.Role,
		IntentSource:   resp.IntentSource,
		Intent:         resp.Intent,
		SQLPreview:     resp.SQLPreview,
		Summary:        resp.Summary,
		Charts:         resp.Charts,
		Table:          resp.Table,
		ReportMarkdown: resp.ReportMarkdown,
		ReportHTML:     resp.ReportHTML,
	}, nil
}

func (s *AnalysisService) GenerateReportAsync(ctx context.Context, sessionID, question string, limit int, role string) (model.AsyncReportAccepted, error) {
	role = normalizeRole(role)
	intent, source, intentErr := resolveIntent(ctx, s.intentProvider, question, limit)
	if intentErr != nil && s.logger != nil {
		s.logger.Warn("resolve intent fallback", "error", intentErr, "provider", s.intentProvider.Name())
	}
	filtersJSON, _ := json.Marshal(intent.Filters)

	reportID, err := s.store.SaveReport(ctx, model.SavedReport{
		SessionID:     sessionID,
		ReportType:    intent.QueryType,
		QueryText:     question,
		RequestedRole: role,
		FiltersJSON:   string(filtersJSON),
		Status:        "queued",
	})
	if err != nil {
		return model.AsyncReportAccepted{}, err
	}

	s.markReportActive(reportID)
	s.asyncWG.Add(1)
	go func() {
		defer s.asyncWG.Done()
		defer s.unmarkReportActive(reportID)
		s.runAsyncReport(reportID, sessionID, question, role, intent, source)
	}()

	return model.AsyncReportAccepted{
		ReportID:   reportID,
		SessionID:  sessionID,
		ReportType: intent.QueryType,
		Status:     "queued",
	}, nil
}

func (s *AnalysisService) runAsyncReport(reportID int64, sessionID, question, role string, intent model.QueryIntent, source string) {
	const asyncReportGraceMarginMS = 5000
	ctx, cancel := context.WithTimeout(s.asyncCtx, time.Duration(s.config.Analysis.ReportAsyncThreshold+asyncReportGraceMarginMS)*time.Millisecond)
	defer cancel()

	if err := s.store.UpdateReport(ctx, model.SavedReport{
		ReportID: reportID,
		Status:   "running",
	}); err != nil && s.logger != nil {
		s.logger.Warn("mark report running failed", "report_id", reportID, "error", err)
	}

	resp, savedReport, err := s.buildReport(ctx, sessionID, question, role, intent, source)
	if err != nil {
		message := err.Error()
		if errors.Is(err, context.Canceled) && s.asyncCtx.Err() != nil {
			message = "async report canceled during service shutdown"
		}
		s.markReportFailed(reportID, message)
		if s.logger != nil {
			s.logger.Warn("async report failed", "report_id", reportID, "error", err)
		}
		return
	}

	savedReport.ReportID = reportID
	if err := s.updateReportWithFinalizeContext(savedReport); err != nil && s.logger != nil {
		s.logger.Warn("finalize async report failed", "report_id", reportID, "error", err)
	}
	if s.logger != nil {
		s.logger.Info("async report generated", "report_id", reportID, "role", resp.Role, "query_type", resp.Intent.QueryType)
	}
}

func (s *AnalysisService) buildReport(ctx context.Context, sessionID, question, role string, intent model.QueryIntent, source string) (model.ReportResponse, model.SavedReport, error) {
	resp, err := s.queryWithIntent(ctx, sessionID, question, role, intent, source)
	if err != nil {
		return model.ReportResponse{}, model.SavedReport{}, err
	}
	if resp.ReportMarkdown == "" {
		resp.ReportMarkdown = buildReportMarkdown(resp.Intent, resp.Summary, resp.Table)
	}
	if resp.ReportHTML == "" {
		resp.ReportHTML = buildReportHTML(resp.Intent, resp.Summary, resp.Table, resp.Charts)
	}

	filtersJSON, _ := json.Marshal(resp.Intent.Filters)
	chartPayloadJSON, _ := json.Marshal(resp.Charts)
	savedReport := model.SavedReport{
		SessionID:        sessionID,
		ReportType:       resp.Intent.QueryType,
		QueryText:        question,
		RequestedRole:    role,
		FiltersJSON:      string(filtersJSON),
		ReportMarkdown:   resp.ReportMarkdown,
		ReportHTML:       resp.ReportHTML,
		ChartPayloadJSON: string(chartPayloadJSON),
		Status:           "generated",
	}
	return model.ReportResponse{
		SessionID:      resp.SessionID,
		Question:       resp.Question,
		Role:           resp.Role,
		IntentSource:   resp.IntentSource,
		Intent:         resp.Intent,
		SQLPreview:     resp.SQLPreview,
		Summary:        resp.Summary,
		Charts:         resp.Charts,
		Table:          resp.Table,
		ReportMarkdown: resp.ReportMarkdown,
		ReportHTML:     resp.ReportHTML,
	}, savedReport, nil
}

func (s *AnalysisService) GetReportStatus(ctx context.Context, reportID int64, role string) (model.ReportStatusResponse, bool, error) {
	role = normalizeRole(role)
	report, found, err := s.store.GetReport(ctx, reportID)
	if err != nil || !found {
		return model.ReportStatusResponse{}, found, err
	}
	return model.ReportStatusResponse{
		ReportID:     report.ReportID,
		Status:       report.Status,
		Ready:        report.Status == "generated",
		ErrorMessage: report.ErrorMessage,
	}, true, nil
}

func (s *AnalysisService) ListReports(ctx context.Context, sessionID string, limit int, role string) (model.ReportListResponse, error) {
	role = normalizeRole(role)
	normalizedLimit := normalizeLimit(limit)
	items, total, err := s.store.ListReports(ctx, sessionID, normalizedLimit)
	if err != nil {
		return model.ReportListResponse{}, err
	}

	return model.ReportListResponse{
		Items: sanitizeReportList(role, items),
		Pagination: model.Pagination{
			Total:  total,
			Offset: 0,
			Limit:  normalizedLimit,
		},
	}, nil
}

func (s *AnalysisService) GetReport(ctx context.Context, reportID int64, role string) (model.ReportDetail, bool, error) {
	role = normalizeRole(role)
	report, found, err := s.store.GetReport(ctx, reportID)
	if err != nil || !found {
		return model.ReportDetail{}, found, err
	}
	return sanitizeReportDetail(role, report), true, nil
}

func (s *AnalysisService) DeleteReport(ctx context.Context, reportID int64) (bool, error) {
	return s.store.DeleteReport(ctx, reportID)
}

func (s *AnalysisService) Shutdown(ctx context.Context) error {
	if s.asyncCancel != nil {
		s.asyncCancel()
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		s.asyncWG.Wait()
	}()

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		s.markReportsFailed(s.activeReportIDs(), "async report canceled during service shutdown")
		return ctx.Err()
	}
}

func (s *AnalysisService) markReportActive(reportID int64) {
	s.activeMu.Lock()
	defer s.activeMu.Unlock()
	s.activeReports[reportID] = struct{}{}
}

func (s *AnalysisService) unmarkReportActive(reportID int64) {
	s.activeMu.Lock()
	defer s.activeMu.Unlock()
	delete(s.activeReports, reportID)
}

func (s *AnalysisService) activeReportIDs() []int64 {
	s.activeMu.Lock()
	defer s.activeMu.Unlock()

	ids := make([]int64, 0, len(s.activeReports))
	for reportID := range s.activeReports {
		ids = append(ids, reportID)
	}
	return ids
}

func (s *AnalysisService) markReportFailed(reportID int64, message string) {
	s.markReportsFailed([]int64{reportID}, message)
}

func (s *AnalysisService) markReportsFailed(reportIDs []int64, message string) {
	for _, reportID := range reportIDs {
		if err := s.updateReportWithFinalizeContext(model.SavedReport{
			ReportID:     reportID,
			Status:       "failed",
			ErrorMessage: message,
		}); err != nil && s.logger != nil {
			s.logger.Warn("mark async report failed during finalize", "report_id", reportID, "error", err)
		}
	}
}

func (s *AnalysisService) updateReportWithFinalizeContext(report model.SavedReport) error {
	finalizeCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return s.store.UpdateReport(finalizeCtx, report)
}
