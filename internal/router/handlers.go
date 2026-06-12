package router

import (
	"context"
	"strconv"
	"strings"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
)

func healthz(service Service) app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		if err := service.Health(ctx); err != nil {
			c.JSON(consts.StatusServiceUnavailable, map[string]string{"status": "degraded", "error": err.Error()})
			return
		}
		c.JSON(consts.StatusOK, map[string]string{"status": "ok"})
	}
}

func handleAnalysisQuery(service Service) app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		var req struct {
			SessionID string `json:"session_id"`
			Question  string `json:"question"`
			Limit     int    `json:"limit,omitempty"`
			Role      string `json:"role,omitempty"`
		}
		if err := c.BindJSON(&req); err != nil {
			c.JSON(consts.StatusBadRequest, map[string]string{"error": "invalid_json"})
			return
		}
		if req.Question == "" {
			c.JSON(consts.StatusBadRequest, map[string]string{"error": "question_required"})
			return
		}
		if req.Role == "" {
			req.Role = string(c.GetHeader("X-User-Role"))
		}

		resp, err := service.Query(ctx, req.SessionID, req.Question, req.Limit, req.Role)
		if err != nil {
			c.JSON(consts.StatusInternalServerError, map[string]string{"error": "query_failed"})
			return
		}
		c.JSON(consts.StatusOK, resp)
	}
}

func handleReport(service Service) app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		var req struct {
			SessionID string `json:"session_id"`
			Question  string `json:"question"`
			Limit     int    `json:"limit,omitempty"`
			Role      string `json:"role,omitempty"`
		}
		if err := c.BindJSON(&req); err != nil {
			c.JSON(consts.StatusBadRequest, map[string]string{"error": "invalid_json"})
			return
		}
		if req.Question == "" {
			c.JSON(consts.StatusBadRequest, map[string]string{"error": "question_required"})
			return
		}
		if req.Role == "" {
			req.Role = string(c.GetHeader("X-User-Role"))
		}

		resp, err := service.GenerateReport(ctx, req.SessionID, req.Question, req.Limit, req.Role)
		if err != nil {
			c.JSON(consts.StatusInternalServerError, map[string]string{"error": "report_failed"})
			return
		}
		c.JSON(consts.StatusOK, resp)
	}
}

func handleAsyncReport(service Service) app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		var req struct {
			SessionID string `json:"session_id"`
			Question  string `json:"question"`
			Limit     int    `json:"limit,omitempty"`
			Role      string `json:"role,omitempty"`
		}
		if err := c.BindJSON(&req); err != nil {
			c.JSON(consts.StatusBadRequest, map[string]string{"error": "invalid_json"})
			return
		}
		if req.Question == "" {
			c.JSON(consts.StatusBadRequest, map[string]string{"error": "question_required"})
			return
		}
		if req.Role == "" {
			req.Role = string(c.GetHeader("X-User-Role"))
		}

		resp, err := service.GenerateReportAsync(ctx, req.SessionID, req.Question, req.Limit, req.Role)
		if err != nil {
			c.JSON(consts.StatusInternalServerError, map[string]string{"error": "async_report_failed"})
			return
		}
		c.JSON(consts.StatusAccepted, resp)
	}
}

func handleListReports(service Service) app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		role := string(c.GetHeader("X-User-Role"))
		limit, err := strconv.Atoi(c.DefaultQuery("limit", "20"))
		if err != nil {
			c.JSON(consts.StatusBadRequest, map[string]string{"error": "invalid_limit"})
			return
		}

		resp, err := service.ListReports(ctx, c.Query("session_id"), limit, role)
		if err != nil {
			c.JSON(consts.StatusInternalServerError, map[string]string{"error": "list_reports_failed"})
			return
		}
		c.JSON(consts.StatusOK, resp)
	}
}

func handleGetReport(service Service) app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		reportID, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil || reportID <= 0 {
			c.JSON(consts.StatusBadRequest, map[string]string{"error": "invalid_report_id"})
			return
		}

		role := string(c.GetHeader("X-User-Role"))
		report, found, err := service.GetReport(ctx, reportID, role)
		if err != nil {
			c.JSON(consts.StatusInternalServerError, map[string]string{"error": "get_report_failed"})
			return
		}
		if !found {
			c.JSON(consts.StatusNotFound, map[string]string{"error": "report_not_found"})
			return
		}
		c.JSON(consts.StatusOK, report)
	}
}

func handleGetReportStatus(service Service) app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		reportID, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil || reportID <= 0 {
			c.JSON(consts.StatusBadRequest, map[string]string{"error": "invalid_report_id"})
			return
		}

		role := string(c.GetHeader("X-User-Role"))
		status, found, err := service.GetReportStatus(ctx, reportID, role)
		if err != nil {
			c.JSON(consts.StatusInternalServerError, map[string]string{"error": "get_report_status_failed"})
			return
		}
		if !found {
			c.JSON(consts.StatusNotFound, map[string]string{"error": "report_not_found"})
			return
		}
		c.JSON(consts.StatusOK, status)
	}
}

func handleExportReport(service Service) app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		reportID, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil || reportID <= 0 {
			c.JSON(consts.StatusBadRequest, map[string]string{"error": "invalid_report_id"})
			return
		}

		format := strings.ToLower(strings.TrimSpace(c.DefaultQuery("format", "markdown")))
		if format != "markdown" && format != "html" {
			c.JSON(consts.StatusBadRequest, map[string]string{"error": "invalid_export_format"})
			return
		}
		role := string(c.GetHeader("X-User-Role"))
		report, found, err := service.GetReport(ctx, reportID, role)
		if err != nil {
			c.JSON(consts.StatusInternalServerError, map[string]string{"error": "export_report_failed"})
			return
		}
		if !found {
			c.JSON(consts.StatusNotFound, map[string]string{"error": "report_not_found"})
			return
		}
		if report.Status != "generated" {
			c.JSON(consts.StatusConflict, map[string]string{"error": "report_not_ready"})
			return
		}

		switch format {
		case "html":
			if strings.TrimSpace(report.ReportHTML) == "" {
				c.JSON(consts.StatusForbidden, map[string]string{"error": "report_content_hidden"})
				return
			}
			c.Header("Content-Disposition", "attachment; filename=analysis-report.html")
			c.Data(consts.StatusOK, "text/html; charset=utf-8", []byte(report.ReportHTML))
		default:
			if strings.TrimSpace(report.ReportMarkdown) == "" {
				c.JSON(consts.StatusForbidden, map[string]string{"error": "report_content_hidden"})
				return
			}
			c.Header("Content-Disposition", "attachment; filename=analysis-report.md")
			c.Data(consts.StatusOK, "text/markdown; charset=utf-8", []byte(report.ReportMarkdown))
		}
	}
}

func handleDeleteReport(service Service) app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		reportID, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil || reportID <= 0 {
			c.JSON(consts.StatusBadRequest, map[string]string{"error": "invalid_report_id"})
			return
		}

		deleted, err := service.DeleteReport(ctx, reportID)
		if err != nil {
			c.JSON(consts.StatusInternalServerError, map[string]string{"error": "delete_report_failed"})
			return
		}
		if !deleted {
			c.JSON(consts.StatusNotFound, map[string]string{"error": "report_not_found"})
			return
		}
		c.JSON(consts.StatusOK, map[string]any{"report_id": reportID, "deleted": true})
	}
}
