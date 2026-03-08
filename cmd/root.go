package cmd

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "amd",
	Short: "AMD CLI — AdvancedMD operations for agent use",
	Long:  "CLI tool for verifying patients, adding patients, and finding availability in AdvancedMD.",
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.AddCommand(authCmd)
	rootCmd.AddCommand(verifyPatientCmd)
	rootCmd.AddCommand(addPatientCmd)
	rootCmd.AddCommand(findAvailabilityCmd)
	rootCmd.AddCommand(bookApptCmd)
}
