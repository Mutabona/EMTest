package middleware

import (
	"EMTest/pkg/requestctx"
	"context"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

func RequestTraceMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		reqID := c.Request().Header.Get("X-Request-ID")
		if reqID == "" {
			reqID = uuid.New().String()
		}

		traceID := c.Request().Header.Get("X-Trace-ID")
		if traceID == "" {
			traceID = uuid.New().String()
		}

		ctx := context.WithValue(c.Request().Context(), requestctx.RequestIDKey{}, reqID)
		ctx = context.WithValue(ctx, requestctx.TraceIDKey{}, traceID)
		c.SetRequest(c.Request().WithContext(ctx))

		c.Response().Header().Set("X-Request-ID", reqID)
		c.Response().Header().Set("X-Trace-ID", traceID)

		return next(c)
	}
}
