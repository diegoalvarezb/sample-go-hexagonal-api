package cli

import (
	"fmt"
	"runtime"

	"github.com/spf13/cobra"
	"github.com/user/boilerplate-api-go/internal/core/application/ports/inbound"
)

// BuildInfo contiene información de la compilación
var BuildInfo = struct {
	Version   string
	GitCommit string
	BuildDate string
	GoVersion string
}{
	Version:   "0.1.0",
	GitCommit: "development",
	BuildDate: "unknown",
	GoVersion: runtime.Version(),
}

// NewVersionCommand crea un nuevo comando para mostrar la versión
func NewVersionCommand(userService inbound.UserService) *cobra.Command {
	versionCmd := &cobra.Command{
		Use:   "version",
		Short: "Show the CLI version information",
		Long:  `Display version information about the CLI.`,
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("Version:    %s\n", BuildInfo.Version)
			fmt.Printf("Git commit: %s\n", BuildInfo.GitCommit)
			fmt.Printf("Built:      %s\n", BuildInfo.BuildDate)
			fmt.Printf("Go version: %s\n", BuildInfo.GoVersion)
		},
	}

	return versionCmd
}
