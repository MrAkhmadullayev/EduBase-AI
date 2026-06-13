package usecase

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"edubase-ai/internal/domain"
	"edubase-ai/internal/repository"
)

type ConfigUsecase struct {
	configs repository.SystemConfigRepository
	cipher  ConfigCipher
}

type ConfigUpdateInput struct {
	Key      string `json:"key"`
	Value    string `json:"value"`
	IsSecret bool   `json:"isSecret"`
}

type ConfigDTO struct {
	Key       string    `json:"key"`
	Value     *string   `json:"value"`
	IsSecret  bool      `json:"isSecret"`
	HasValue  bool      `json:"hasValue"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func NewConfigUsecase(configs repository.SystemConfigRepository, cipher ConfigCipher) *ConfigUsecase {
	return &ConfigUsecase{configs: configs, cipher: cipher}
}

func (uc *ConfigUsecase) List(ctx context.Context) ([]ConfigDTO, error) {
	configs, err := uc.configs.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]ConfigDTO, 0, len(configs))
	for _, cfg := range configs {
		dto := ConfigDTO{
			Key:       cfg.Key,
			IsSecret:  cfg.IsSecret,
			HasValue:  cfg.ValueEncrypted != "",
			UpdatedAt: cfg.UpdatedAt,
		}
		if !cfg.IsSecret && cfg.ValueEncrypted != "" {
			value, err := uc.cipher.Decrypt(cfg.ValueEncrypted)
			if err != nil {
				// Skip decryption error for public values, mark as no value
				dto.HasValue = false
			} else {
				dto.Value = &value
			}
		}
		result = append(result, dto)
	}
	return result, nil
}

func (uc *ConfigUsecase) Upsert(ctx context.Context, adminID string, inputs []ConfigUpdateInput) ([]ConfigDTO, error) {
	if len(inputs) == 0 {
		return nil, domain.ErrInvalidInput
	}

	now := time.Now().UTC()
	for _, input := range inputs {
		key := canonicalConfigKey(input.Key)
		value := strings.TrimSpace(input.Value)
		if key == "" || value == "" {
			return nil, domain.ErrInvalidInput
		}

		encrypted, err := uc.cipher.Encrypt(value)
		if err != nil {
			return nil, err
		}

		cfg := &domain.SystemConfig{
			Key:            key,
			ValueEncrypted: encrypted,
			IsSecret:       input.IsSecret || inferredSecretKey(key),
			UpdatedBy:      adminID,
			UpdatedAt:      now,
		}
		if err := uc.configs.Upsert(ctx, cfg); err != nil {
			return nil, err
		}
	}

	return uc.List(ctx)
}

func (uc *ConfigUsecase) GetAISettings(ctx context.Context) (AISettings, error) {
	values, err := uc.decryptedConfigMap(ctx)
	if err != nil {
		return AISettings{}, err
	}

	modelID := firstNonEmpty(values[domain.ConfigModelID], values[domain.ConfigBedrockModelID])
	settings := AISettings{
		AWSAccessKeyID:     values[domain.ConfigAWSAccessKeyID],
		AWSSecretAccessKey: values[domain.ConfigAWSSecretAccessKey],
		AWSRegion:          values[domain.ConfigAWSRegion],
		ModelID:            modelID,
		MaxTokens:          100000,
		Temperature:        0.7,
	}

	if raw := strings.TrimSpace(values[domain.ConfigMaxTokens]); raw != "" {
		maxTokens, err := strconv.Atoi(raw)
		if err != nil || maxTokens <= 0 {
			return AISettings{}, fmt.Errorf("%w: max_tokens must be a positive integer", domain.ErrInvalidInput)
		}
		settings.MaxTokens = maxTokens
	}
	if raw := strings.TrimSpace(values[domain.ConfigTemperature]); raw != "" {
		temperature, err := strconv.ParseFloat(raw, 64)
		if err != nil || temperature < 0 || temperature > 1 {
			return AISettings{}, fmt.Errorf("%w: temperature must be between 0 and 1", domain.ErrInvalidInput)
		}
		settings.Temperature = temperature
	}

	if settings.AWSAccessKeyID == "" ||
		settings.AWSSecretAccessKey == "" ||
		settings.AWSRegion == "" ||
		settings.ModelID == "" {
		return AISettings{}, domain.ErrConfigMissing
	}

	return settings, nil
}

func (uc *ConfigUsecase) decryptedConfigMap(ctx context.Context) (map[string]string, error) {
	configs, err := uc.configs.FindAll(ctx)
	if err != nil {
		return nil, err
	}
	values := make(map[string]string, len(configs))
	for _, cfg := range configs {
		value, err := uc.cipher.Decrypt(cfg.ValueEncrypted)
		if err != nil {
			return nil, err
		}
		values[cfg.Key] = value
	}
	return values, nil
}

func canonicalConfigKey(key string) string {
	key = strings.TrimSpace(strings.ToLower(key))
	key = strings.ReplaceAll(key, "-", "_")
	key = strings.ReplaceAll(key, " ", "_")
	return key
}

func inferredSecretKey(key string) bool {
	key = canonicalConfigKey(key)
	return strings.Contains(key, "secret") ||
		strings.Contains(key, "access_key") ||
		strings.Contains(key, "api_key") ||
		strings.Contains(key, "credential") ||
		strings.Contains(key, "token")
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func IsConfigMissing(err error) bool {
	return errors.Is(err, domain.ErrConfigMissing)
}
