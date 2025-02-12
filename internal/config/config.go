package config

import (
	"os"
)

// Config holds application configuration
type Config struct {
	ServerPort  string
	MongoURI    string
	MongoDBName string
	JWTSecret   string
}

// LoadConfig loads configuration from environment variables
func LoadConfig() *Config {
	return &Config{
		ServerPort:  getEnv("SERVER_PORT", "8080"),
		MongoURI:    getEnv("MONGO_URI", "mongodb://localhost:27017"),
		MongoDBName: getEnv("MONGO_DB_NAME", "go_note"),
		JWTSecret:   getEnv("JWT_SECRET", "jwt-secret-key"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
