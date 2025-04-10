package cli

import (
	"fmt"
	"runtime"

	"github.com/spf13/cobra"
	"github.com/user/boilerplate-api-go/internal/core/infrastructure/config"
)

// VersionCommand is a named type for the version command
type VersionCommand *cobra.Command

// NewVersionCommand creates a new command to show the application version
func NewVersionCommand(appConfig *config.Config) VersionCommand {
	version := appConfig.Application.Version
	buildDate := appConfig.Application.BuildDate
	goVersion := runtime.Version()

	versionCmd := &cobra.Command{
		Use:   "version",
		Short: "Show the application version information",
		Long:  `Display version information about the application.`,
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("Version:    %s\n", version)
			fmt.Printf("Built:      %s\n", buildDate)
			fmt.Printf("Go version: %s\n", goVersion)
		},
	}

	return versionCmd
}
