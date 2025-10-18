package appcfg

import (
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type AppConfig struct {
	Host                string
	Port                string
	WatchConfigInterval time.Duration
	ReadHeaderTimeout   int
}

func NewAppConfig() *AppConfig {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	defaultWatchDuration, _ := time.ParseDuration("10s")
	appcfg := &AppConfig{
		Host:                getEnvOrDefaultStr("HOST", "0.0.0.0"),
		Port:                getEnvOrDefaultStr("PORT", "8080"),
		WatchConfigInterval: getEnvOrDefaultDur("CONFIG_WATCH_INTERVAL", defaultWatchDuration),
	}

	return appcfg
}

func getEnvOrDefaultStr(name, defaultValue string) string {
	if val := os.Getenv(name); val != "" {
		return val
	}
	return defaultValue
}

func getEnvOrDefaultDur(name string, defaultValue time.Duration) time.Duration {
	val := os.Getenv(name)
	if val == "" {
		return defaultValue
	}
	dur, err := time.ParseDuration(val)
	if err != nil {
		t, _ := time.ParseDuration("0s")
		return t
	}
	return dur
}
