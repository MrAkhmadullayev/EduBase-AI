package appconfig

import (
	"errors"
	"net/url"
	"os"
	"strings"
	"time"
)

type Config struct {
	MongoURI            string
	MongoDatabase       string
	JWTSecret           string
	JWTAccessTTL        time.Duration
	ConfigEncryptionKey string
	ServerPort          string
	CORSOrigins         []string
}

func Load() (*Config, error) {
	mongoURI := os.Getenv("MONGO_URI")
	if mongoURI == "" {
		mongoURI = "mongodb+srv://edubase:edubaseai@edubaseai.hlfkpqr.mongodb.net/edubase?appName=edubaseai"
	}
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "kamida-32-belgili-maxfiy-jwt-secret"
	}
	encryptionKey := os.Getenv("CONFIG_ENCRYPTION_KEY")
	if encryptionKey == "" {
		encryptionKey = "wD+u+3EVdoE7Zp0ERjvPwAPhq9TWUzIj3cP7rsXIv54=" // O'ng yerga base64 qiymatni qo'yish
	}
	if mongoURI == "" {
		return nil, errors.New("MONGO_URI is required")
	}
	if jwtSecret == "" {
		return nil, errors.New("JWT_SECRET is required")
	}
	if encryptionKey == "" {
		return nil, errors.New("CONFIG_ENCRYPTION_KEY is required")
	}

	serverPort := strings.TrimSpace(os.Getenv("SERVER_PORT"))
	if serverPort == "" {
		serverPort = "8080"
	}

	origins := splitCSV(os.Getenv("CORS_ORIGINS"))
	if len(origins) == 0 {
		origins = []string{"http://localhost:3000"}
	}

	return &Config{
		MongoURI:            mongoURI,
		MongoDatabase:       databaseNameFromURI(mongoURI),
		JWTSecret:           jwtSecret,
		JWTAccessTTL:        24 * time.Hour,
		ConfigEncryptionKey: encryptionKey,
		ServerPort:          serverPort,
		CORSOrigins:         origins,
	}, nil
}

func splitCSV(value string) []string {
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			result = append(result, part)
		}
	}
	return result
}

func databaseNameFromURI(mongoURI string) string {
	parsed, err := url.Parse(mongoURI)
	if err != nil {
		return "edubase_ai"
	}
	db := strings.Trim(parsed.Path, "/")
	if db == "" {
		return "edubase_ai"
	}
	if idx := strings.Index(db, "/"); idx >= 0 {
		db = db[:idx]
	}
	if db == "" {
		return "edubase_ai"
	}
	return db
}
