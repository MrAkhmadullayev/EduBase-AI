package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"edubase-ai/internal/domain"
	"edubase-ai/internal/infrastructure/appconfig"
	"edubase-ai/internal/infrastructure/mongodb"
	"edubase-ai/internal/infrastructure/security"
)

func main() {
	email := flag.String("email", "", "admin email")
	password := flag.String("password", "", "admin password")
	fullName := flag.String("full-name", "EduBase Admin", "admin full name")
	flag.Parse()

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	if err := run(*email, *password, *fullName); err != nil {
		logger.Error("admin seed failed", "error", err)
		os.Exit(1)
	}
	logger.Info("admin user created", "email", strings.ToLower(strings.TrimSpace(*email)))
}

func run(email, password, fullName string) error {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || password == "" {
		return fmt.Errorf("email and password flags are required")
	}
	if len(password) < 12 {
		return fmt.Errorf("admin password must be at least 12 characters")
	}

	cfg, err := appconfig.Load()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	client, db, err := mongodb.Connect(ctx, cfg.MongoURI, cfg.MongoDatabase)
	if err != nil {
		return err
	}
	defer func() {
		_ = client.Disconnect(context.Background())
	}()

	if err := mongodb.EnsureIndexes(ctx, db); err != nil {
		return err
	}

	hash, err := security.NewBcryptHasher().Hash(password)
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	user := &domain.User{
		Email:        email,
		PasswordHash: hash,
		FullName:     strings.TrimSpace(fullName),
		Role:         domain.RoleAdmin,
		Status:       domain.UserStatusActive,
		CreatedAt:    now,
		UpdatedAt:    now,
		LastSeenAt:   now,
	}
	return mongodb.NewUserRepository(db).Create(ctx, user)
}
