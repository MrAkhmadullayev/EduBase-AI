package usecase

import (
	"context"
	"testing"

	"edubase-ai/internal/domain"
)

type memoryConfigRepo struct {
	configs map[string]domain.SystemConfig
}

func newMemoryConfigRepo() *memoryConfigRepo {
	return &memoryConfigRepo{configs: map[string]domain.SystemConfig{}}
}

func (r *memoryConfigRepo) Upsert(_ context.Context, cfg *domain.SystemConfig) error {
	r.configs[cfg.Key] = *cfg
	return nil
}

func (r *memoryConfigRepo) FindAll(_ context.Context) ([]domain.SystemConfig, error) {
	result := make([]domain.SystemConfig, 0, len(r.configs))
	for _, cfg := range r.configs {
		result = append(result, cfg)
	}
	return result, nil
}

func (r *memoryConfigRepo) FindByKey(_ context.Context, key string) (*domain.SystemConfig, error) {
	cfg, ok := r.configs[key]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return &cfg, nil
}

type testCipher struct{}

func (testCipher) Encrypt(plaintext string) (string, error) {
	return "enc:" + plaintext, nil
}

func (testCipher) Decrypt(ciphertext string) (string, error) {
	return ciphertext[len("enc:"):], nil
}

func TestConfigUsecaseEncryptsAndMasksSecrets(t *testing.T) {
	repo := newMemoryConfigRepo()
	uc := NewConfigUsecase(repo, testCipher{})

	configs, err := uc.Upsert(context.Background(), "665f2d56e1a2b3c4d5e6f701", []ConfigUpdateInput{
		{Key: "aws_secret_access_key", Value: "plain-secret", IsSecret: true},
		{Key: "aws_region", Value: "us-east-1", IsSecret: false},
	})
	if err != nil {
		t.Fatalf("upsert configs: %v", err)
	}
	if repo.configs[domain.ConfigAWSSecretAccessKey].ValueEncrypted == "plain-secret" {
		t.Fatal("secret value must be encrypted at rest")
	}

	var sawSecret bool
	var sawRegion bool
	for _, cfg := range configs {
		if cfg.Key == domain.ConfigAWSSecretAccessKey {
			sawSecret = true
			if cfg.Value != nil {
				t.Fatal("secret value must be masked in list response")
			}
			if !cfg.HasValue {
				t.Fatal("secret should report HasValue")
			}
		}
		if cfg.Key == domain.ConfigAWSRegion {
			sawRegion = true
			if cfg.Value == nil || *cfg.Value != "us-east-1" {
				t.Fatalf("expected plaintext non-secret region, got %+v", cfg.Value)
			}
		}
	}
	if !sawSecret || !sawRegion {
		t.Fatalf("missing configs in response: %+v", configs)
	}
}

func TestConfigUsecaseBuildsAISettings(t *testing.T) {
	uc := NewConfigUsecase(newMemoryConfigRepo(), testCipher{})
	_, err := uc.Upsert(context.Background(), "665f2d56e1a2b3c4d5e6f701", []ConfigUpdateInput{
		{Key: "aws_access_key_id", Value: "access", IsSecret: true},
		{Key: "aws_secret_access_key", Value: "secret", IsSecret: true},
		{Key: "aws_region", Value: "us-east-1", IsSecret: false},
		{Key: "model_id", Value: "us.anthropic.test", IsSecret: false},
		{Key: "max_tokens", Value: "1000", IsSecret: false},
		{Key: "temperature", Value: "0.25", IsSecret: false},
	})
	if err != nil {
		t.Fatalf("upsert: %v", err)
	}

	settings, err := uc.GetAISettings(context.Background())
	if err != nil {
		t.Fatalf("settings: %v", err)
	}
	if settings.AWSAccessKeyID != "access" || settings.AWSSecretAccessKey != "secret" {
		t.Fatalf("unexpected credentials: %+v", settings)
	}
	if settings.MaxTokens != 1000 || settings.Temperature != 0.25 {
		t.Fatalf("unexpected generation settings: %+v", settings)
	}
}
