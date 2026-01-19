package config

import (
	"os"
	"strconv"
)

// Config holds the application configuration
type Config struct {
	ServerPort int
	ServerHost string
}

// Load loads the configuration from environment variables with defaults
func Load() *Config {
	port := 8080
	if p := os.Getenv("SERVER_PORT"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil {
			port = parsed
		}
	}

	host := ""
	if h := os.Getenv("SERVER_HOST"); h != "" {
		host = h
	}

	return &Config{
		ServerPort: port,
		ServerHost: host,
	}
}

// Address returns the server address in host:port format
func (c *Config) Address() string {
	return c.ServerHost + ":" + strconv.Itoa(c.ServerPort)
}
