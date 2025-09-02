package config

import "os"

type Config struct {
	ServicePort    string
	Environment    string
	PostgresConfig *PostgresConfig
	SQLLiteConfig  *SQLLiteConfig
}

type PostgresConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
}

type SQLLiteConfig struct {
	ConnectionDSN string
}

func NewConfig() *Config {

	return &Config{
		ServicePort: GetString("SERVICE_PORT", "8080"),
		Environment: GetString("ENVIRONMENT", "PROD"),
		PostgresConfig: &PostgresConfig{
			Host:     GetString("POSTGRES_HOST", "localhost"),
			Port:     GetString("POSTGRES_PORT", "5432"),
			User:     GetString("POSTGRES_USER", "postgres"),
			Password: GetString("POSTGRES_PASSWORD", "postgres"),
			DBName:   GetString("POSTGRES_DB_NAME", "lunar_rockets"),
			SSLMode:  GetString("POSTGRES_SSL_MODE", "disable"),
		},
		SQLLiteConfig: &SQLLiteConfig{
			ConnectionDSN: os.Getenv("SQLLITE_CONNECTION_DSN"),
		},
	}
}
