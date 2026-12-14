package rest

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/labstack/echo/v5"
)

const (
	headerElasticProduct   = "X-Elastic-Product"
	elasticProductName     = "Elasticsearch"
	headerMagnifierVersion = "X-Magnifier-Version"
	magnifierVersion       = "0.1.0"
)

func productHeaders(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		headers := c.Response().Header()
		headers.Set(headerElasticProduct, elasticProductName)
		headers.Set(headerMagnifierVersion, magnifierVersion)
		return next(c)
	}
}

func requestLogger(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		start := time.Now()
		err := next(c)
		if err != nil {
			// Resolve the final status before logging. The error is handled exactly once.
			c.Echo().HTTPErrorHandler(c, err)
		}
		_, status := echo.ResolveResponseStatus(c.Response(), err)
		level := slog.LevelInfo
		if status >= http.StatusInternalServerError {
			level = slog.LevelError
		} else if status >= http.StatusBadRequest {
			level = slog.LevelWarn
		}
		req := c.Request()
		c.Logger().LogAttrs(req.Context(), level, "request completed", slog.Group("http",
			slog.String("method", req.Method),
			slog.String("route", c.Path()),
			slog.Int("status", status),
			slog.Duration("duration", time.Since(start)),
		))
		return nil
	}
}
