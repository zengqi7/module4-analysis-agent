package router

import (
	"context"
	"log/slog"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/cloudwego/hertz/pkg/protocol/consts"

	"module4-analysis-agent/internal/model"
)

type Service interface {
	Health(ctx context.Context) error
	Query(ctx context.Context, sessionID, question string, limit int, role string) (model.QueryResponse, error)
	GenerateReport(ctx context.Context, sessionID, question string, limit int, role string) (model.ReportResponse, error)
	GenerateReportAsync(ctx context.Context, sessionID, question string, limit int, role string) (model.AsyncReportAccepted, error)
	GetReportStatus(ctx context.Context, reportID int64, role string) (model.ReportStatusResponse, bool, error)
	ListReports(ctx context.Context, sessionID string, limit int, role string) (model.ReportListResponse, error)
	GetReport(ctx context.Context, reportID int64, role string) (model.ReportDetail, bool, error)
	DeleteReport(ctx context.Context, reportID int64) (bool, error)
}

type Options struct {
	AdminToken     string
	AllowAnonymous bool
	RateLimit      RateLimitOptions
	Logger         *slog.Logger
}

func BuildWithOptions(addr string, service Service, options Options) *server.Hertz {
	h := server.Default(server.WithHostPorts(addr))

	h.GET("/", frontendAsset("index.html", "text/html; charset=utf-8"))
	h.GET("/styles.css", frontendAsset("styles.css", "text/css; charset=utf-8"))
	h.GET("/app.js", frontendAsset("app.js", "application/javascript; charset=utf-8"))
	h.GET("/healthz", healthz(service))

	admin := h.Group("/", authMiddleware(options.AdminToken, options.AllowAnonymous), rateLimitMiddleware(options.RateLimit, options.Logger))
	admin.POST("/api/analysis/query", handleAnalysisQuery(service))
	admin.POST("/api/analysis/report", handleReport(service))
	admin.POST("/api/analysis/report/async", handleAsyncReport(service))
	admin.GET("/api/analysis/reports", handleListReports(service))
	admin.GET("/api/analysis/reports/:id", handleGetReport(service))
	admin.GET("/api/analysis/reports/:id/status", handleGetReportStatus(service))
	admin.GET("/api/analysis/reports/:id/export", handleExportReport(service))
	admin.DELETE("/api/analysis/reports/:id", handleDeleteReport(service))

	return h
}

func authMiddleware(token string, allowAnonymous bool) app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		if token == "" {
			if allowAnonymous {
				c.Next(ctx)
				return
			}
			c.AbortWithStatusJSON(consts.StatusServiceUnavailable, map[string]string{"error": "auth_not_configured"})
			return
		}
		if string(c.GetHeader("Authorization")) != "Bearer "+token {
			c.AbortWithStatusJSON(consts.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}
		c.Next(ctx)
	}
}
