package logger

import (
	"EMTest/pkg/requestctx"
	"context"

	"go.uber.org/zap"
)

type Logger struct {
	base *zap.Logger
}

func New(base *zap.Logger) *Logger {
	return &Logger{base: base}
}

func (l *Logger) withContext(ctx context.Context, fields []zap.Field) *zap.Logger {
	if reqID, ok := ctx.Value(requestctx.RequestIDKey{}).(string); ok && reqID != "" {
		fields = append(fields, zap.String("requestId", reqID))
	}
	if traceID, ok := ctx.Value(requestctx.TraceIDKey{}).(string); ok && traceID != "" {
		fields = append(fields, zap.String("traceId", traceID))
	}

	return l.base.With(fields...)
}

func (l *Logger) Debug(ctx context.Context, msg string, fields ...zap.Field) {
	l.withContext(ctx, fields).Debug(msg)
}

func (l *Logger) Info(ctx context.Context, msg string, fields ...zap.Field) {
	l.withContext(ctx, fields).Info(msg)
}

func (l *Logger) Warn(ctx context.Context, msg string, fields ...zap.Field) {
	l.withContext(ctx, fields).Warn(msg)
}

func (l *Logger) Error(ctx context.Context, msg string, fields ...zap.Field) {
	l.withContext(ctx, fields).Error(msg)
}

func (l *Logger) Fatal(ctx context.Context, msg string, fields ...zap.Field) {
	l.withContext(ctx, fields).Fatal(msg)
}

func (l *Logger) Panic(ctx context.Context, msg string, fields ...zap.Field) {
	l.withContext(ctx, fields).Panic(msg)
}
