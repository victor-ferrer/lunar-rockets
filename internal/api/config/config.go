package config

import "os"

type Config struct {
	ServicePort    string
	Envrionment    string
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
		ServicePort: os.Getenv("SERVICE_PORT"),
		Envrionment: os.Getenv("ENVIRONMENT"),
		PostgresConfig: &PostgresConfig{
			Host:     os.Getenv("POSTGRES_HOST"),
			Port:     os.Getenv("POSTGRES_PORT"),
			User:     os.Getenv("POSTGRES_USER"),
			Password: os.Getenv("POSTGRES_PASSWORD"),
			DBName:   os.Getenv("POSTGRES_DB_NAME"),
			SSLMode:  os.Getenv("POSTGRES_SSL_MODE"),
		},
		SQLLiteConfig: &SQLLiteConfig{
			ConnectionDSN: os.Getenv("SQLLITE_CONNECTION_DSN"),
		},
	}
}
