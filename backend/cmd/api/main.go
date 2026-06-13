package main

import (
	"bufio"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"edubase-ai/internal/delivery/httpapi"
	"edubase-ai/internal/infrastructure/ai"
	"edubase-ai/internal/infrastructure/appconfig"
	"edubase-ai/internal/infrastructure/mongodb"
	"edubase-ai/internal/infrastructure/security"
	"edubase-ai/internal/usecase"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	if err := run(logger); err != nil {
		logger.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	loadEnv(logger)
	cfg, err := appconfig.Load()
	if err != nil {
		return err
	}

	cipher, err := security.NewAESCipher(cfg.ConfigEncryptionKey)
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	client, db, err := mongodb.Connect(ctx, cfg.MongoURI, cfg.MongoDatabase)
	if err != nil {
		return err
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = client.Disconnect(shutdownCtx)
	}()

	if err := mongodb.EnsureIndexes(ctx, db); err != nil {
		return err
	}

	userRepo := mongodb.NewUserRepository(db)
	chatRepo := mongodb.NewChatSessionRepository(db)
	messageRepo := mongodb.NewMessageRepository(db)
	configRepo := mongodb.NewSystemConfigRepository(db)
	usageRepo := mongodb.NewUsageRepository(db)

	hasher := security.NewBcryptHasher()
	tokens := security.NewJWTService(cfg.JWTSecret, cfg.JWTAccessTTL)
	bedrock := ai.NewBedrockClient()

	configsUC := usecase.NewConfigUsecase(configRepo, cipher)
	authUC := usecase.NewAuthUsecase(userRepo, hasher, tokens)
	chatsUC := usecase.NewChatUsecase(chatRepo, messageRepo, usageRepo, configsUC, bedrock)
	metricsUC := usecase.NewMetricsUsecase(userRepo, chatRepo, messageRepo, usageRepo)
	adminUsersUC := usecase.NewAdminUsersUsecase(userRepo, hasher)

	router := httpapi.NewRouter(httpapi.RouterDeps{
		CORSOrigins: cfg.CORSOrigins,
		Tokens:      tokens,
		Users:       userRepo,
		Auth:        httpapi.NewAuthHandler(authUC),
		Chats:       httpapi.NewChatHandler(chatsUC),
		Configs:     httpapi.NewConfigHandler(configsUC),
		Metrics:     httpapi.NewMetricsHandler(metricsUC),
		AdminUsers:  httpapi.NewAdminUsersHandler(adminUsersUC),
		Files:       httpapi.NewFileUploadHandler(),
	})

	server := &http.Server{
		Addr:              ":" + cfg.ServerPort,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      0,
		IdleTimeout:       120 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("EduBase AI backend is listening", "port", cfg.ServerPort, "database", cfg.MongoDatabase)
		errCh <- server.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return server.Shutdown(shutdownCtx)
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}

func loadEnv(logger *slog.Logger) {
	paths := []string{".env", "../.env"}
	var file *os.File
	var err error
	for _, p := range paths {
		file, err = os.Open(p)
		if err == nil {
			break
		}
	}
	if err != nil {
		logger.Warn("No .env file found, using system environment variables", "error", err)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		val := strings.TrimSpace(parts[1])
		if (strings.HasPrefix(val, "\"") && strings.HasSuffix(val, "\"")) ||
			(strings.HasPrefix(val, "'") && strings.HasSuffix(val, "'")) {
			val = val[1 : len(val)-1]
		}
		if strings.Contains(val, "replace-with-") {
			continue
		}
		if os.Getenv(key) == "" {
			os.Setenv(key, val)
		}
	}
	logger.Info("Loaded environment variables from .env file")
}
