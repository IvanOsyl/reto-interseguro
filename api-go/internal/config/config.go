// Package config carga la configuración del servicio desde variables de entorno.
package config

import "os"

// Config agrupa los parámetros configurables de la Matrix API.
type Config struct {
	Port        string // Puerto HTTP de escucha
	JWTSecret   string // Secreto compartido HS256 (debe coincidir con la Stats API)
	StatsAPIURL string // URL base de la Stats API (API 2)
	AuthUser    string // Usuario demo para /login
	AuthPass    string // Password demo para /login
}

// Load construye la configuración aplicando valores por defecto razonables.
func Load() Config {
	return Config{
		Port:        getenv("PORT", "3000"),
		JWTSecret:   getenv("JWT_SECRET", "super-secret-shared-key-change-me"),
		StatsAPIURL: getenv("STATS_API_URL", "http://localhost:4000"),
		AuthUser:    getenv("AUTH_USERNAME", "admin"),
		AuthPass:    getenv("AUTH_PASSWORD", "admin123"),
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
