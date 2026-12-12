// Package config reads settings from the environment (and .env next to the binary).
package config

import (
	"bufio"
	"errors"
	"os"
	"strings"
)

type Config struct {
	Env         string
	Addr        string
	DatabaseURL string
	OwnerURL    string // migrations only
	JWTSecret   []byte
	StorageDir  string
	CORSOrigins []string
	TrustProxy  bool
	SMTPHost    string
	SMTPPort    string
	SMTPUser    string
	SMTPPass    string
	SMTPFrom    string
	AppURL      string
}

func (c Config) Production() bool { return c.Env != "development" }

func Load() (Config, error) {
	loadDotEnv(".env")
	c := Config{
		Env: get("APP_ENV", "development"), Addr: get("HTTP_ADDR", ":8090"),
		DatabaseURL: os.Getenv("DATABASE_URL"), OwnerURL: os.Getenv("MIGRATE_DATABASE_URL"),
		JWTSecret: []byte(os.Getenv("JWT_SECRET")), StorageDir: get("STORAGE_DIR", ".storage"),
		CORSOrigins: strings.Split(get("CORS_ORIGINS", "http://localhost:5174"), ","),
		TrustProxy:  get("TRUST_PROXY", "false") == "true",
		SMTPHost:    os.Getenv("SMTP_HOST"), SMTPPort: get("SMTP_PORT", "587"),
		SMTPUser: os.Getenv("SMTP_USER"), SMTPPass: os.Getenv("SMTP_PASSWORD"),
		SMTPFrom: get("SMTP_FROM", "no-reply@rhaitech.online"), AppURL: os.Getenv("APP_URL"),
	}
	if c.DatabaseURL == "" {
		return c, errors.New("config: DATABASE_URL is required")
	}
	if len(c.JWTSecret) < 32 {
		return c, errors.New("config: JWT_SECRET needs at least 32 characters")
	}
	return c, nil
}

func get(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

// loadDotEnv fills variables that are not already set. A missing file is fine.
func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		k, v, ok := strings.Cut(strings.TrimSpace(sc.Text()), "=")
		if ok && !strings.HasPrefix(k, "#") && os.Getenv(k) == "" {
			_ = os.Setenv(k, strings.Trim(v, `"'`))
		}
	}
}
