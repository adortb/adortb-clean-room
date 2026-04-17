package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/adortb/adortb-clean-room/internal/api"
	"github.com/adortb/adortb-clean-room/internal/executor"
	"github.com/adortb/adortb-clean-room/internal/privacy"
	"github.com/adortb/adortb-clean-room/internal/query"
)

const defaultPort = "8096"

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	budget := privacy.NewBudgetManager()

	validator := query.NewValidator()
	sandbox := query.NewSandbox(validator, nil) // 允许表名由 executor 层控制

	// noop DB executor（生产环境替换为真实数据库实现）
	db := &noopDBExecutor{}

	runner := executor.NewRunner(sandbox, budget, db)
	handler := api.NewHandler(budget, runner)

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      mux,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	go func() {
		logger.Info("clean room server starting", "port", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server error", "err", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("shutdown error", "err", err)
	}
	logger.Info("server stopped")
}

// noopDBExecutor 返回空结果，供开发和测试时使用
type noopDBExecutor struct{}

func (n *noopDBExecutor) ExecQuery(_ context.Context, sql string) ([]privacy.ResultRow, error) {
	// 生产环境应连接 PostgreSQL / ClickHouse 执行查询
	_ = sql
	return nil, fmt.Errorf("no database configured; set DB_DSN environment variable")
}
