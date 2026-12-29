// Package config loads application configuration from environment variables.
package config

import (
	"fmt"
	"net"
	"os"
	"strconv"
)

const (
	defaultHost = "0.0.0.0"
	defaultPort = uint16(8081)
)

// Config holds the runtime configuration for the HTTP server.
type Config struct {
	Host string
	Port uint16
}

// LoadFromEnv reads HOST and PORT from the environment, falling back to defaults.
func LoadFromEnv() (Config, error) {
	host := os.Getenv("HOST")
	if host == "" {
		host = defaultHost
	}

	port := defaultPort
	if rawPort, ok := os.LookupEnv("PORT"); ok {
		parsed, err := strconv.ParseUint(rawPort, 10, 16)
		if err != nil {
			return Config{}, fmt.Errorf("PORT must be a number between 0 and 65535, got '%s'", rawPort)
		}
		port = uint16(parsed)
	}

	return Config{Host: host, Port: port}, nil
}

// Address returns the host:port string the server binds to.
func (c Config) Address() string {
	return net.JoinHostPort(c.Host, strconv.Itoa(int(c.Port)))
}
