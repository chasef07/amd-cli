package cmd

import (
	"net/http"
	"time"

	"amd-cli/internal/auth"
	"amd-cli/internal/config"
	"amd-cli/internal/domain"
	"amd-cli/internal/output"

	"github.com/spf13/cobra"
)

var authCmd = &cobra.Command{
	Use:   "auth",
	Short: "Authenticate with AdvancedMD and cache the token",
	Long:  "Performs the 2-step AdvancedMD login and saves the token to disk. Run this before other commands, or on a cron every ~20 hours.",
	Run:   runAuth,
}

func runAuth(cmd *cobra.Command, args []string) {
	cfg, err := config.Load()
	if err != nil {
		output.Failf("config error: %v", err)
	}

	httpClient := &http.Client{Timeout: 30 * time.Second}

	authenticator := auth.NewAuthenticator(auth.Credentials{
		Username:  cfg.AdvancedMDUsername,
		Password:  cfg.AdvancedMDPassword,
		OfficeKey: cfg.AdvancedMDOfficeKey,
		AppName:   cfg.AdvancedMDAppName,
	}, httpClient)

	token, webserverURL, err := authenticator.Authenticate()
	if err != nil {
		output.Failf("authentication failed: %v", err)
	}

	tokenData := domain.BuildTokenData(token, webserverURL)

	if err := auth.SaveToken(cfg.TokenCachePath, tokenData); err != nil {
		output.Failf("failed to save token: %v", err)
	}

	output.JSON(map[string]string{
		"status":    "authenticated",
		"message":   "Token cached successfully",
		"expiresAt": tokenData.ExpiresAt,
		"cachePath": cfg.TokenCachePath,
	})
}
