package config

import (
	"log"
	"os"
	"strconv"
)

// GetEnv returns the current environment (e.g., "development", "production")
func GetEnv() string {
	return getEnvironmentValue("ENV")
}

// GetDataSourceURL returns the database connection string
func GetDataSourceURL() string {
	return getEnvironmentValue("DATA_SOURCE_URL")
}

// GetPaymentServiceUrl returns the payment service connection string
func GetPaymentServiceUrl() string {
	return getEnvironmentValue("PAYMENT_SERVICE_URL")
}

// GetApplicationPort returns the port as an integer; crashes if invalid
func GetApplicationPort() int {
	portStr := getEnvironmentValue("APPLICATION_PORT")
	port, err := strconv.Atoi(portStr)
	if err != nil {
		log.Fatalf("Port: %s is invalid: %v", portStr, err)
	}
	return port
}

// Internal helper to fetch env vars or fail hard if missing
func getEnvironmentValue(key string) string {
	val := os.Getenv(key)
	if val == "" {
		log.Fatalf("%s environment variable is missing", key)
	}
	return val
}
