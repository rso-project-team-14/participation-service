// Package config reads the service configuration from environment variables.
package config

import "os"

type Config struct {
	Port        string
	ServiceName string
	LogLevel    string
}

func Load() Config {
	return Config{
		Port:        getenv("PORT", "8080"),
		ServiceName: getenv("SERVICE_NAME", "participation"),
		LogLevel:    getenv("LOG_LEVEL", "info"),
	}
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
