package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	serverURL string
	username  string
)

const appVersion = "0.0.1"

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:     "teleauth-client",
	Short:   "A client to interact with the Teleauth server",
	Version: appVersion,
	Long: `Teleauth client is a CLI tool to authenticate against a Teleauth server.
You can start the authentication process and verify it.`,
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
