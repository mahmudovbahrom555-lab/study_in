// Package main — точка входа в API.
//
// Жизненный цикл:
//  1. Загрузка конфигурации
//  2. Инициализация логгера
//  3. Подключение к PostgreSQL и Redis
//  4. Создание HTTP сервера
//  5. Запуск сервера
//  6. Ожидание сигнала остановки
//  7. Graceful shutdown
package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/config"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/infrastructure/fcm"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/infrastructure/monitoring"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/infrastructure/postgres"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/infrastructure/queue"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/infrastructure/redis"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/infrastructure/sms"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/pkg/logger"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/server"
)

func main() {
	if err := run(); err != nil {
		// Логгер ещё может быть не инициализирован — используем stderr.
		slog.Error("application failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	log := logger.New(cfg.Log.Level, cfg.Log.Format)
	slog.SetDefault(log)

	log.Info("starting repetapp api",
		slog.String("version", cfg.Server.Version),
		slog.String("env", cfg.Server.Env),
	)

	// Sentry — no-op when DSN is empty
	if err := monitoring.InitSentry(cfg.Sentry.DSN, cfg.Server.Env, cfg.Server.Version); err != nil {
		return err
	}
	defer monitoring.FlushSentry()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Auto-migrate when AUTO_MIGRATE=true (default in production Docker image)
	if os.Getenv("AUTO_MIGRATE") == "true" {
		if err := autoMigrate(cfg.Database.URL, "file://migrations"); err != nil {
			return err
		}
		log.Info("migrations applied")
	}

	// PostgreSQL
	db, err := postgres.Connect(ctx, cfg.Database.URL, cfg.Database.MaxConns)
	if err != nil {
		return err
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.Error("close db", slog.String("error", err.Error()))
		}
	}()
	log.Info("postgres connected")

	// Redis
	redisClient, err := redis.Connect(ctx, cfg.Redis.Addr, cfg.Redis.Password, cfg.Redis.DB)
	if err != nil {
		return err
	}
	defer func() {
		if err := redisClient.Close(); err != nil {
			log.Error("close redis", slog.String("error", err.Error()))
		}
	}()
	log.Info("redis connected")

	// SMS sender (used by Asynq worker)
	var smsSender sms.Sender
	if cfg.SMS.Provider == "eskiz" {
		smsSender = sms.NewEskizSender(cfg.SMS.EskizEmail, cfg.SMS.EskizPassword, cfg.SMS.EskizFrom)
	} else {
		smsSender = sms.NewMockSender()
	}

	// FCM pusher (optional)
	var pusher queue.Pusher
	fcmPusher, err := fcm.New(cfg.FCM.CredentialsPath, cfg.FCM.ProjectID,
		postgres.NewNotificationRepository(db).DeleteDeviceToken, log)
	if err != nil {
		log.Warn("push notifications disabled", slog.Any("reason", err))
	} else {
		pusher = fcmPusher
	}

	// HTTP server (must be created before worker so AIProcessor is available)
	srv := server.New(cfg, log, db, redisClient)

	// Удаление загруженных, но не прикреплённых файлов (G10) — раз в час.
	go srv.RunFileCleanup(ctx)
	// Удаление истёкших сообщений чата — раз в минуту.
	go srv.RunChatCleanup(ctx)
	// «Урок через час» — проверка раз в минуту по расписанию групп.
	go srv.RunLessonReminders(ctx)
	go srv.RunWeeklyDigests(ctx)

	// Asynq worker — runs in background goroutine
	worker := queue.NewWorker(cfg.Redis.Addr, cfg.Redis.Password, 10, log, smsSender, pusher, srv.AIProcessor())
	go func() {
		if err := worker.Start(); err != nil {
			log.Error("asynq worker error", slog.String("error", err.Error()))
		}
	}()
	defer worker.Stop()

	// Запускаем сервер в горутине, чтобы main мог ждать сигнал остановки.
	errCh := make(chan error, 1)
	go func() {
		if err := srv.Start(); err != nil {
			errCh <- err
		}
	}()

	// Graceful shutdown по SIGINT/SIGTERM.
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-sigCh:
		log.Info("shutdown signal received", slog.String("signal", sig.String()))
	case err := <-errCh:
		log.Error("server error", slog.String("error", err.Error()))
		return err
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("shutdown error", slog.String("error", err.Error()))
		return err
	}

	log.Info("shutdown complete")
	return nil
}

func autoMigrate(dbURL, migrationsPath string) error {
	m, err := migrate.New(migrationsPath, dbURL)
	if err != nil {
		return err
	}
	defer m.Close()
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}
	return nil
}
