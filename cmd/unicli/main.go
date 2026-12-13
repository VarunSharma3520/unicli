package main

import (
	"fmt"
	"os"

	"github.com/VarunSharma3520/unicli/internal/config"
	"github.com/VarunSharma3520/unicli/internal/pm"
	"github.com/VarunSharma3520/unicli/internal/tui"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:           "unicli",
	Short:         "Interactive interfaces for command-line tools",
	SilenceUsage:  true,
	SilenceErrors: true,
}

func main() {
	settings, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	// No arguments -> open TUI.
	if len(os.Args) == 1 {
		if err := tui.Run(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	// Add package-manager commands.
	commands, err := pm.Commands(settings)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	rootCmd.AddCommand(commands...)

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
