package config

import (
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
)

const defaultHTTPAddr = "127.0.0.1:8080"

// Config contains the local web server configuration.
type Config struct {
	HTTPAddr string
}

// Load reads configuration from the environment and keeps the unauthenticated
// local MVP bound to a loopback address by default.
func Load() (Config, error) {
	address := strings.TrimSpace(os.Getenv("HTTP_ADDR"))
	if address == "" {
		address = defaultHTTPAddr
	}
	if err := validateHTTPAddr(address); err != nil {
		return Config{}, fmt.Errorf("invalid HTTP_ADDR: %w", err)
	}
	return Config{HTTPAddr: address}, nil
}

func validateHTTPAddr(address string) error {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return errors.New("must be a loopback IP address and valid TCP port")
	}
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsLoopback() {
		return errors.New("host must be a loopback IP address")
	}
	for _, digit := range port {
		if digit < '0' || digit > '9' {
			return errors.New("port must contain only decimal digits")
		}
	}
	portNumber, err := strconv.Atoi(port)
	if err != nil || portNumber < 1 || portNumber > 65535 {
		return errors.New("port must be between 1 and 65535")
	}
	return nil
}
