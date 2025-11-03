package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	// Database configuration
	DatabaseURL string // Direct database URL (takes precedence if provided)
	DBHost      string
	DBPort      string
	DBUser      string
	DBPassword  string
	DBName      string
	DBSSLMode   string

	// JWT configuration
	JWTSecret string
	JWTExpiry string

	// Server configuration
	ServerPort string
	ServerHost string

	// Admin credentials
	AdminUsername string
	AdminPassword string
	
	// Environment
	Environment string

    // Database reset (drop and recreate tables)
    DBReset bool

	// Email configuration
	EmailProvider string
	ResendAPIKey  string
	EmailFrom     string
	EmailFromName string
	FrontendURL   string
}

func LoadConfig() *Config {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, using environment variables")
	}

    // Check for DATABASE_URL first (common in cloud platforms like Render, Heroku, etc.)
    databaseURL := getEnv("DATABASE_URL", "")
    
    return &Config{
        // Database configuration
        // If DATABASE_URL is provided, use it directly; otherwise use individual components
        DatabaseURL: databaseURL,
        DBHost:      getEnv("DB_HOST", ""),
        DBPort:      getEnv("DB_PORT", ""),
        DBUser:      getEnv("DB_USER", ""),
        DBPassword:  getEnv("DB_PASSWORD", ""),
        DBName:      getEnv("DB_NAME", ""),
        DBSSLMode:   getEnv("DB_SSL_MODE", "disable"),

        // JWT (required secret)
        JWTSecret: getEnvOrFatal("JWT_SECRET"),
        JWTExpiry: getEnv("JWT_EXPIRY", "24h"),

        // Server
        ServerPort: getEnv("SERVER_PORT", "8080"),
        ServerHost: getEnv("SERVER_HOST", "localhost"),

        // Admin seed (required)
        AdminUsername: getEnvOrFatal("ADMIN_USERNAME"),
        AdminPassword: getEnvOrFatal("ADMIN_PASSWORD"),

        // Environment and reset flag
        Environment: getEnv("ENVIRONMENT", "development"),
        DBReset:     getEnv("DB_RESET", "false") == "true",

        // Email configuration
        EmailProvider: getEnv("EMAIL_PROVIDER", "resend"),
        ResendAPIKey:  getEnv("RESEND_API_KEY", ""),
        EmailFrom:     getEnv("EMAIL_FROM", ""),
        EmailFromName: getEnv("EMAIL_FROM_NAME", "Employee List"),
        FrontendURL:   getEnv("FRONTEND_URL", "http://localhost:3000"),
    }
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvOrFatal(key string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    log.Fatalf("missing required env var: %s", key)
    return ""
}
