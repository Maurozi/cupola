package config

import (
	"bufio"
	"os"
	"strings"
)

// Config holds runtime settings loaded from environment variables and optional .env file.
type Config struct {
	Port       string
	WGAppID    string
	CORSOrigin string
	DBPath     string
}

// Load reads .env if present (without overriding real env vars) and returns Config.
func Load() Config {
	loadDotEnv(".env")

	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = "8080"
	}

	appID := strings.TrimSpace(os.Getenv("WG_APP_ID"))
	if appID == "" {
		appID = "1efc1580766405313cab5981517917a4"
	}

	corsOrigin := strings.TrimSpace(os.Getenv("CORS_ORIGIN"))
	if corsOrigin == "" {
		corsOrigin = "*"
	}

	dbPath := strings.TrimSpace(os.Getenv("DB_PATH"))
	if dbPath == "" {
		dbPath = "./data/calendar.json"
	}

	return Config{
		Port:       port,
		WGAppID:    appID,
		CORSOrigin: corsOrigin,
		DBPath:     dbPath,
	}
}

func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		idx := strings.IndexByte(line, '=')
		if idx <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:idx])
		val := strings.TrimSpace(line[idx+1:])
		val = strings.Trim(val, `"'`)
		if os.Getenv(key) == "" {
			_ = os.Setenv(key, val)
		}
	}
}
