package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds the application configuration
type Config struct {
	ServerPort     string
	GRPCPort       string
	DBHost         string
	DBPort         string
	DBUser         string
	DBPassword     string
	DBName         string
	JWTSecret      string
	TokenExpiry    time.Duration
	MaxConnections int
}

// LoadConfig loads the configuration from environment variables
func LoadConfig() *Config {
	// Default values
	config := &Config{
		ServerPort:     "8080",
		GRPCPort:       "50051",
		DBHost:         "mysql",
		DBPort:         "3306",
		DBUser:         "root",
		DBPassword:     "password",
		DBName:         "sensor_data",
		JWTSecret:      "default_jwt_secret",
		TokenExpiry:    24 * time.Hour,
		MaxConnections: 10,
	}

	// Override with environment variables if provided
	if port := os.Getenv("SERVER_PORT"); port != "" {
		config.ServerPort = port
	}

	if port := os.Getenv("GRPC_PORT"); port != "" {
		config.GRPCPort = port
	}

	if host := os.Getenv("DB_HOST"); host != "" {
		config.DBHost = host
	}

	if port := os.Getenv("DB_PORT"); port != "" {
		config.DBPort = port
	}

	if user := os.Getenv("DB_USER"); user != "" {
		config.DBUser = user
	}

	if password := os.Getenv("DB_PASSWORD"); password != "" {
		config.DBPassword = password
	}

	if name := os.Getenv("DB_NAME"); name != "" {
		config.DBName = name
	}

	if secret := os.Getenv("JWT_SECRET"); secret != "" {
		config.JWTSecret = secret
	}

	if expiry := os.Getenv("TOKEN_EXPIRY_HOURS"); expiry != "" {
		if hours, err := strconv.Atoi(expiry); err == nil {
			config.TokenExpiry = time.Duration(hours) * time.Hour
		}
	}

	if maxConn := os.Getenv("MAX_CONNECTIONS"); maxConn != "" {
		if val, err := strconv.Atoi(maxConn); err == nil {
			config.MaxConnections = val
		}
	}

	return config
}

// GetDSN returns the database connection string
func (c *Config) GetDSN() string {
	return c.DBUser + ":" + c.DBPassword + "@tcp(" + c.DBHost + ":" + c.DBPort + ")/" + c.DBName + "?parseTime=true"
}