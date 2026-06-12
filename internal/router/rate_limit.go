package router

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
)

type RateLimitOptions struct {
	QueryPerMinute  int
	ReportPerMinute int
	ListPerMinute   int
}

type windowCounter struct {
	windowStart time.Time
	count       int
}

var (
	rateLimitMu sync.Mutex
	rateLimitDB = map[string]*windowCounter{}
	lastPruneAt time.Time
)

func rateLimitMiddleware(options RateLimitOptions, logger *slog.Logger) app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		limit := limitForPath(string(c.Path()), options)
		if limit <= 0 {
			c.Next(ctx)
			return
		}

		key := hashToken(string(c.GetHeader("Authorization"))) + "|" + c.ClientIP() + "|" + string(c.Path())
		now := time.Now()

		rateLimitMu.Lock()
		pruneRateLimitEntries(now)
		entry, ok := rateLimitDB[key]
		if !ok || now.Sub(entry.windowStart) >= time.Minute {
			entry = &windowCounter{windowStart: now, count: 0}
			rateLimitDB[key] = entry
		}
		entry.count++
		allowed := entry.count <= limit
		rateLimitMu.Unlock()

		if !allowed {
			if logger != nil {
				logger.Warn("rate limit exceeded", "path", string(c.Path()), "ip", c.ClientIP())
			}
			c.AbortWithStatusJSON(consts.StatusTooManyRequests, map[string]string{"error": "rate_limited"})
			return
		}

		c.Next(ctx)
	}
}

func pruneRateLimitEntries(now time.Time) {
	if !lastPruneAt.IsZero() && now.Sub(lastPruneAt) < time.Minute {
		return
	}
	lastPruneAt = now
	for key, entry := range rateLimitDB {
		if now.Sub(entry.windowStart) >= 2*time.Minute {
			delete(rateLimitDB, key)
		}
	}
}

func hashToken(raw string) string {
	if raw == "" {
		return "anon"
	}
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:8])
}

func limitForPath(path string, options RateLimitOptions) int {
	switch path {
	case "/api/analysis/query":
		return options.QueryPerMinute
	case "/api/analysis/report", "/api/analysis/report/async":
		return options.ReportPerMinute
	case "/api/analysis/reports":
		return options.ListPerMinute
	default:
		if strings.HasPrefix(path, "/api/analysis/reports/") {
			return options.ListPerMinute
		}
		return options.QueryPerMinute
	}
}
