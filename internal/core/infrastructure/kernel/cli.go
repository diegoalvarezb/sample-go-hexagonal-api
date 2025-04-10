package kernel

import (
	"fmt"
	"os"

	"bitbucket.org/diegoalvarezb/boilerplate-api-go/internal/core"
	"github.com/spf13/cobra"
)

// RunCLIServer starts the CLI application
func RunCLIServer() error {
	// Create the root command
	rootCmd := &cobra.Command{
		Use:   "boilerplate-cli",
		Short: "CLI for boilerplate API operations",
		Long:  `A command line interface for managing and interacting with the boilerplate API.`,
	}

	// Get the current working directory
	wd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("get working directory: %w", err)
	}

	// Initialize the container
	container, err := core.InitializeContainer(wd)
	if err != nil {
		return fmt.Errorf("initialize container: %w", err)
	}

	// Add commands with injected dependencies
	rootCmd.AddCommand(
		container.CliVersionCommand,
		container.CliStatusCommand,
	)

	// Run the CLI
	return rootCmd.Execute()
}
