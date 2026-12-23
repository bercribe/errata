package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	URL    string
	APIKey string
}

func read(v string) (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, "miniflux", v)
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("reading config: %w", err)
	}
	return strings.TrimSpace(string(data)), nil
}

func Load() (Config, error) {
	var c Config
	var err error

	c.APIKey, err = read("api_key")
	if err != nil {
		return c, err
	}
	c.URL, err = read("url")
	if err != nil {
		return c, err
	}

	return c, nil
}
