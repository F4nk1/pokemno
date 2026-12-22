package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

const (
	defaultDevAccessSecret  = "default_dev_access_secret_pokemno"
	defaultDevRefreshSecret = "default_dev_refresh_secret_pokemno"
)

type Config struct {
	Server   Server   `json:"server"`
	Database Database `json:"database"`
}

func getEnv(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func parseOrigins(raw string) []string {
	parts := strings.Split(raw, ",")
	origins := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			origins = append(origins, trimmed)
		}
	}
	return origins
}

func NewConfiguration() *Config {
	_ = godotenv.Load()
	_ = godotenv.Load("backend/.env")

	env := strings.ToLower(getEnv("APP_ENV", "development"))
	isDev := env == "development" || env == "dev" || env == "test"

	accessFallback := ""
	refreshFallback := ""
	if isDev {
		accessFallback = defaultDevAccessSecret
		refreshFallback = defaultDevRefreshSecret
	}

	defaultOrigins := "http://localhost:3000,http://localhost:5173,http://localhost:8080"

	return &Config{
		Server: Server{
			Port:           getEnv("SERVER_PORT", "8080"),
			Env:            env,
			AccessSecret:   getEnv("ACCESS_SECRET", accessFallback),
			RefreshSecret:  getEnv("REFRESH_SECRET", refreshFallback),
			AllowedOrigins: parseOrigins(getEnv("CORS_ALLOWED_ORIGINS", defaultOrigins)),
		},
		Database: Database{
			Driver:   "pgx",
			Name:     getEnv("DB_NAME", "pokemno"),
			UserName: getEnv("DB_USER", "postgres"),
			Password: os.Getenv("DB_PASSWORD"),
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
	}
}

func (c *Config) IsDev() bool {
	env := strings.ToLower(c.Server.Env)
	return env == "development" || env == "dev" || env == "test"
}

func (c *Config) Validate() error {
	if !c.IsDev() {
		if len(c.Server.AccessSecret) < 32 || c.Server.AccessSecret == defaultDevAccessSecret {
			return errors.New("ACCESS_SECRET must be set to a strong secret (min 32 chars) outside development")
		}
		if len(c.Server.RefreshSecret) < 32 || c.Server.RefreshSecret == defaultDevRefreshSecret {
			return errors.New("REFRESH_SECRET must be set to a strong secret (min 32 chars) outside development")
		}
		if c.Database.Password == "" {
			return errors.New("DB_PASSWORD must be set outside development")
		}
	}
	if c.Server.Port == "" {
		return errors.New("SERVER_PORT must not be empty")
	}
	return nil
}

func (c *Config) GetStringDBConnection() string {
	u := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(c.Database.UserName, c.Database.Password),
		Host:   fmt.Sprintf("%s:%s", c.Database.Host, c.Database.Port),
		Path:   c.Database.Name,
	}
	q := u.Query()
	q.Set("sslmode", c.Database.SSLMode)
	u.RawQuery = q.Encode()
	return u.String()
}
