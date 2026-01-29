package main

import (
	"EMTest/internal/config"
	"EMTest/internal/port/http/v1/handler"
	"EMTest/internal/subscription/infra"
	"EMTest/internal/subscription/service"
	"EMTest/pkg/database"
	"EMTest/pkg/logger"
	"EMTest/pkg/middleware"
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "EMTest/docs"

	"github.com/labstack/echo/v4"
	echoMiddleware "github.com/labstack/echo/v4/middleware"
	echoSwagger "github.com/swaggo/echo-swagger"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"
)

const cfgPath = ".env"
const migrationsPath = "file://./migrations"

// @title Subscription Service API
// @version 1.0.0
// @description API для управления подписками
// @BasePath /api/v1
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg, err := config.New(cfgPath)
	if err != nil {
		log.Fatal(err)
	}

	db := database.NewPostgres(ctx, cfg.DB.DSN())
	defer db.Close()

	database.RunMigrations(cfg.DB.DSN(), migrationsPath)

	baseLogger, err := zap.NewProduction(zap.AddStacktrace(zap.FatalLevel))
	if err != nil {
		log.Fatal(err)
	}
	ctxLogger := logger.New(baseLogger)

	repo := infra.NewSubscriptionRepository(db)
	subscriptionService := service.NewSubscriptionService(repo, ctxLogger)
	httpHandler := handler.New(subscriptionService)

	e := echo.New()
	e.Use(
		middleware.RequestTraceMiddleware,
		middleware.ErrorMiddleware,
		middleware.LoggingMiddleware(ctxLogger),
		echoMiddleware.ContextTimeoutWithConfig(echoMiddleware.ContextTimeoutConfig{
			Timeout: cfg.App.Timeout,
		}),
		echoMiddleware.Recover(),
	)
	e.GET("/swagger/*", echoSwagger.WrapHandler)

	api := e.Group(cfg.App.BasePath)
	api.POST("/subscriptions", httpHandler.CreateSubscription)
	api.GET("/subscriptions/:id", httpHandler.GetSubscriptionByID)
	api.GET("/subscriptions", httpHandler.ListSubscriptions)
	api.PATCH("/subscriptions/:id", httpHandler.UpdateSubscription)
	api.DELETE("/subscriptions/:id", httpHandler.DeleteSubscription)
	api.GET("/subscriptions/cost", httpHandler.GetSubscriptionsCost)

	g, gCtx := errgroup.WithContext(ctx)

	g.Go(func() error {
		if err := e.Start(":" + cfg.App.Port); err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	})

	g.Go(func() error {
		<-gCtx.Done()

		ctxShutdown, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		baseLogger.Info("shutting down HTTP")
		if err := e.Shutdown(ctxShutdown); err != nil {
			baseLogger.Error("HTTP shutdown", zap.Error(err))
			return err
		}

		db.Close()

		return nil
	})

	if err := g.Wait(); err != nil {
		baseLogger.Error("service terminated", zap.Error(err))
		os.Exit(1)
	}
	baseLogger.Info("graceful shutdown complete")
}
