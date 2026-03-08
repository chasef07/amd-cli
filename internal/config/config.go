package config

import (
	"fmt"
	"os"
	"path/filepath"
)

type Config struct {
	AdvancedMDUsername  string
	AdvancedMDPassword  string
	AdvancedMDOfficeKey string
	AdvancedMDAppName   string
	TokenCachePath      string
}

func Load() (*Config, error) {
	cfg := &Config{
		AdvancedMDUsername:  os.Getenv("ADVANCEDMD_USERNAME"),
		AdvancedMDPassword:  os.Getenv("ADVANCEDMD_PASSWORD"),
		AdvancedMDOfficeKey: os.Getenv("ADVANCEDMD_OFFICE_KEY"),
		AdvancedMDAppName:   os.Getenv("ADVANCEDMD_APP_NAME"),
		TokenCachePath:      os.Getenv("AMD_TOKEN_PATH"),
	}

	if cfg.TokenCachePath == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("cannot determine home directory: %w", err)
		}
		cfg.TokenCachePath = filepath.Join(home, ".amd", "token.json")
	}

	if cfg.AdvancedMDUsername == "" {
		return nil, fmt.Errorf("ADVANCEDMD_USERNAME is required")
	}
	if cfg.AdvancedMDPassword == "" {
		return nil, fmt.Errorf("ADVANCEDMD_PASSWORD is required")
	}
	if cfg.AdvancedMDOfficeKey == "" {
		return nil, fmt.Errorf("ADVANCEDMD_OFFICE_KEY is required")
	}
	if cfg.AdvancedMDAppName == "" {
		return nil, fmt.Errorf("ADVANCEDMD_APP_NAME is required")
	}

	return cfg, nil
}

// LoadTokenPathOnly loads only the token cache path (for commands that don't need credentials).
func LoadTokenPathOnly() string {
	path := os.Getenv("AMD_TOKEN_PATH")
	if path == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		path = filepath.Join(home, ".amd", "token.json")
	}
	return path
}
