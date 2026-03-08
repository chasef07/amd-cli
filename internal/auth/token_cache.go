package auth

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"amd-cli/internal/domain"
)

func SaveToken(path string, data *domain.TokenData) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("failed to create token directory: %w", err)
	}

	jsonBytes, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal token: %w", err)
	}

	if err := os.WriteFile(path, jsonBytes, 0600); err != nil {
		return fmt.Errorf("failed to write token file: %w", err)
	}

	return nil
}

func LoadToken(path string) (*domain.TokenData, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("no cached token found at %s. Run 'amd auth' first", path)
		}
		return nil, fmt.Errorf("failed to read token file: %w", err)
	}

	var token domain.TokenData
	if err := json.Unmarshal(data, &token); err != nil {
		return nil, fmt.Errorf("failed to parse token file: %w", err)
	}

	if token.IsExpired() {
		return nil, fmt.Errorf("cached token has expired (created: %s). Run 'amd auth' to refresh", token.CreatedAt)
	}

	return &token, nil
}
