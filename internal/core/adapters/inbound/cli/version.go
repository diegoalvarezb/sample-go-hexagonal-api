package cli

import (
	"fmt"
	"runtime"

	"github.com/spf13/cobra"
)

// VersionCommand is a named type for the version command
type VersionCommand *cobra.Command

// BuildInfo contains build information injected via LDFLAGS
var BuildInfo = struct {
	Version   string
	GitCommit string
	BuildDate string
	GoVersion string
}{
	Version:   "dev",
	GitCommit: "none",
	BuildDate: "unknown",
	GoVersion: runtime.Version(),
}

// NewVersionCommand creates a new command to show the application version
func NewVersionCommand() VersionCommand {
	versionCmd := &cobra.Command{
		Use:   "version",
		Short: "Show the application version information",
		Long:  `Display version information about the application.`,
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("Version:    %s\n", BuildInfo.Version)
			fmt.Printf("Git commit: %s\n", BuildInfo.GitCommit)
			fmt.Printf("Built:      %s\n", BuildInfo.BuildDate)
			fmt.Printf("Go version: %s\n", BuildInfo.GoVersion)
		},
	}

	return versionCmd
}
