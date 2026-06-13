package domain

import "time"

const (
	ConfigAWSAccessKeyID     = "aws_access_key_id"
	ConfigAWSSecretAccessKey = "aws_secret_access_key"
	ConfigAWSRegion          = "aws_region"
	ConfigModelID            = "model_id"
	ConfigBedrockModelID     = "bedrock_model_id"
	ConfigMaxTokens          = "max_tokens"
	ConfigTemperature        = "temperature"
)

type SystemConfig struct {
	ID             string
	Key            string
	ValueEncrypted string
	IsSecret       bool
	UpdatedBy      string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}
