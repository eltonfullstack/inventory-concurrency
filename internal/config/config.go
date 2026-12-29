package config

import "os"

type Config struct {
	HTTPPort     string
	DatabaseURL  string
	ServiceName  string
	OTLPEndpoint string
}

func Load() Config {

	httpPort := os.Getenv("HTTP_PORT")
	if httpPort == "" {
		httpPort = "8080"
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "postgres://saga_user:saga_local_password@localhost:5432/inventory_concurrency?sslmode=disable"
	}

	serviceName := os.Getenv("SERVICE_NAME")
	if serviceName == "" {
		serviceName = "inventory-concurrency"
	}

	otlPEndpoint := os.Getenv("OTLP_ENDPOINT")
	if otlPEndpoint == "" {
		otlPEndpoint = "http://localhost:4317"
	}

	return Config{
		HTTPPort:     httpPort,
		DatabaseURL:  databaseURL,
		ServiceName:  serviceName,
		OTLPEndpoint: otlPEndpoint,
	}
}
