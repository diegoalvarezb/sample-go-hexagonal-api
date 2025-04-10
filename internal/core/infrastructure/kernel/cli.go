package kernel

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/user/boilerplate-api-go/internal/core"
	commands "github.com/user/boilerplate-api-go/internal/core/adapters/inbound/cli"
)

// StartCLI starts the CLI application
func StartCLI() error {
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
		commands.NewVersionCommand(container.UserService),
		// commands.NewSeedCommand(...), etc.
	)

	// Run the CLI
	return rootCmd.Execute()
}
