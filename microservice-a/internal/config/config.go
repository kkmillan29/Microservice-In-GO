package config

import (
	"os"
	"strconv"
	"time"

	"github.com/sensor-microservices/microservice-a/internal/domain"
)

// Config holds the application configuration
type Config struct {
	ServerPort     string
	GRPCServerAddr string
	SensorConfig   domain.SensorConfig
}

// LoadConfig loads the configuration from environment variables
func LoadConfig() *Config {
	// Default values
	config := &Config{
		ServerPort:     "8080",
		GRPCServerAddr: "microservice-b:50051",
		SensorConfig: domain.SensorConfig{
			SensorType:     "temperature",
			MinValue:       0.0,
			MaxValue:       100.0,
			GenerationRate: 1000 * time.Millisecond,
		},
	}

	// Override with environment variables if provided
	if port := os.Getenv("SERVER_PORT"); port != "" {
		config.ServerPort = port
	}

	if addr := os.Getenv("GRPC_SERVER_ADDR"); addr != "" {
		config.GRPCServerAddr = addr
	}

	if sensorType := os.Getenv("SENSOR_TYPE"); sensorType != "" {
		config.SensorConfig.SensorType = sensorType
	}

	if minValue := os.Getenv("MIN_VALUE"); minValue != "" {
		if val, err := strconv.ParseFloat(minValue, 64); err == nil {
			config.SensorConfig.MinValue = val
		}
	}

	if maxValue := os.Getenv("MAX_VALUE"); maxValue != "" {
		if val, err := strconv.ParseFloat(maxValue, 64); err == nil {
			config.SensorConfig.MaxValue = val
		}
	}

	if rate := os.Getenv("GENERATION_RATE_MS"); rate != "" {
		if val, err := strconv.Atoi(rate); err == nil {
			config.SensorConfig.GenerationRate = time.Duration(val) * time.Millisecond
		}
	}

	return config
}