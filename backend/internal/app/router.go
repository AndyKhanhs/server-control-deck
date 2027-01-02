package app

import (
	"context"
	"crypto/rand"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var validID = regexp.MustCompile("^[A-Za-z0-9._-]{1,128}$")

func Router(pool *pgxpool.Pool, timeout time.Duration, log *slog.Logger) http.Handler {
	reg := prometheus.NewRegistry()
	count := prometheus.NewCounterVec(prometheus.CounterOpts{Name: "http_requests_total", Help: "Completed HTTP requests by route and status."}, []string{"route", "status"})
	latency := prometheus.NewHistogramVec(prometheus.HistogramOpts{Name: "http_request_duration_seconds", Help: "HTTP request latency."}, []string{"route"})
	reg.MustRegister(count, latency, collectors.NewGoCollector())
	for state, read := range map[string]func(*pgxpool.Stat) int32{"total": (*pgxpool.Stat).TotalConns, "acquired": (*pgxpool.Stat).AcquiredConns, "idle": (*pgxpool.Stat).IdleConns, "max": (*pgxpool.Stat).MaxConns} {
		reg.MustRegister(prometheus.NewGaugeFunc(prometheus.GaugeOpts{Name: "db_pool_connections", Help: "PostgreSQL pool connections by state.", ConstLabels: prometheus.Labels{"state": state}}, func() float64 { return float64(read(pool.Stat())) }))
	}
	r := gin.New()
	r.RedirectTrailingSlash = false
	r.HandleMethodNotAllowed = true
	r.Use(func(c *gin.Context) {
		id := c.GetHeader("X-Request-ID")
		if !validID.MatchString(id) {
			id = rand.Text()
		}
		c.Header("X-Request-ID", id)
		c.Set("request_id", id)
		start := time.Now()
		c.Next()
		path := c.FullPath()
		if path == "" {
			path = "unmatched"
		}
		status := c.Writer.Status()
		elapsed := time.Since(start)
		count.WithLabelValues(path, strconv.Itoa(status)).Inc()
		latency.WithLabelValues(path).Observe(elapsed.Seconds())
		log.Info("request", "request_id", id, "route", path, "status", status, "duration_ms", elapsed.Milliseconds())
	})
	r.NoRoute(func(c *gin.Context) { failure(c, 404, "not_found", "Route not found") })
	r.NoMethod(func(c *gin.Context) { failure(c, 405, "method_not_allowed", "Method not allowed") })
	r.GET("/healthz", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })
	r.GET("/readyz", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), timeout)
		defer cancel()
		if err := pool.Ping(ctx); err != nil {
			failure(c, 503, "database_unavailable", "Database unavailable")
			return
		}
		c.JSON(200, gin.H{"status": "ready"})
	})
	r.GET("/metrics", gin.WrapH(promhttp.HandlerFor(reg, promhttp.HandlerOpts{})))
	return r
}

func failure(c *gin.Context, status int, code, message string) {
	c.JSON(status, gin.H{"code": code, "message": message, "request_id": c.GetString("request_id")})
}
