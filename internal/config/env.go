package config

import (
	"log"
	"os"
	"strconv"
)

// DeviceConfig holds connection settings loaded from environment variables.
type DeviceConfig struct {
	Host string
	User string
	Pass string
	Port int
}

// MustEnv returns a required environment variable or terminates with a clear message.
func MustEnv(key string) string {
	val := os.Getenv(key)
	if val == "" {
		log.Fatalf("missing environment variable: %s", key)
	}
	return val
}

// LoadDevice loads DevNet device credentials and parses the specified port variable.
func LoadDevice(portEnv string) DeviceConfig {
	port, err := strconv.Atoi(MustEnv(portEnv))
	if err != nil {
		log.Fatalf("invalid port in %s: %v", portEnv, err)
	}
	return DeviceConfig{
		Host: MustEnv("DEVNET_HOST"),
		User: MustEnv("DEVNET_USER"),
		Pass: MustEnv("DEVNET_PASS"),
		Port: port,
	}
}
