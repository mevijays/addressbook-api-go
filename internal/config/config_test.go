package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLoadDefaultConfig(t *testing.T) {
	// Clear environment variables
	os.Unsetenv("SERVER_PORT")
	os.Unsetenv("SERVER_HOST")

	cfg := Load()

	assert.Equal(t, 8080, cfg.ServerPort)
	assert.Equal(t, "", cfg.ServerHost)
}

func TestLoadCustomPort(t *testing.T) {
	os.Setenv("SERVER_PORT", "9090")
	defer os.Unsetenv("SERVER_PORT")

	cfg := Load()

	assert.Equal(t, 9090, cfg.ServerPort)
}

func TestLoadInvalidPort(t *testing.T) {
	os.Setenv("SERVER_PORT", "invalid")
	defer os.Unsetenv("SERVER_PORT")

	cfg := Load()

	assert.Equal(t, 8080, cfg.ServerPort) // Falls back to default
}

func TestLoadCustomHost(t *testing.T) {
	os.Setenv("SERVER_HOST", "0.0.0.0")
	defer os.Unsetenv("SERVER_HOST")

	cfg := Load()

	assert.Equal(t, "0.0.0.0", cfg.ServerHost)
}

func TestAddress(t *testing.T) {
	cfg := &Config{
		ServerPort: 8080,
		ServerHost: "",
	}

	assert.Equal(t, ":8080", cfg.Address())
}

func TestAddressWithHost(t *testing.T) {
	cfg := &Config{
		ServerPort: 9090,
		ServerHost: "localhost",
	}

	assert.Equal(t, "localhost:9090", cfg.Address())
}
