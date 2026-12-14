package config

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

// DeviceConfig holds connection settings loaded from environment variables.
type DeviceConfig struct {
	Host string
	User string
	Pass string
	Port int
}

func readRequiredEnv(key string) (string, error) {
	val := strings.TrimSpace(os.Getenv(key))
	if val == "" {
		return "", fmt.Errorf("missing environment variable: %s", key)
	}
	return val, nil
}

// TryLoadDevice loads DevNet device credentials and validates the port range (1-65535).
func TryLoadDevice(portEnv string) (DeviceConfig, error) {
	portRaw, err := readRequiredEnv(portEnv)
	if err != nil {
		return DeviceConfig{}, err
	}
	port, err := strconv.Atoi(portRaw)
	if err != nil {
		return DeviceConfig{}, fmt.Errorf("invalid port in %s: %w", portEnv, err)
	}
	if port < 1 || port > 65535 {
		return DeviceConfig{}, fmt.Errorf("port out of range in %s: %d", portEnv, port)
	}

	host, err := readRequiredEnv("DEVNET_HOST")
	if err != nil {
		return DeviceConfig{}, err
	}
	user, err := readRequiredEnv("DEVNET_USER")
	if err != nil {
		return DeviceConfig{}, err
	}
	pass, err := readRequiredEnv("DEVNET_PASS")
	if err != nil {
		return DeviceConfig{}, err
	}

	return DeviceConfig{
		Host: host,
		User: user,
		Pass: pass,
		Port: port,
	}, nil
}

// MustEnv returns a required environment variable or terminates with a clear message.
func MustEnv(key string) string {
	val, err := readRequiredEnv(key)
	if err != nil {
		log.Fatal(err)
	}
	return val
}

// LoadDevice loads DevNet device credentials and parses the specified port variable.
func LoadDevice(portEnv string) DeviceConfig {
	cfg, err := TryLoadDevice(portEnv)
	if err != nil {
		log.Fatal(err)
	}
	return cfg
}
