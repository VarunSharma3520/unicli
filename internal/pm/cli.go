package pm

import "github.com/spf13/cobra"

// Commands returns all package-manager commands.
func Commands() []*cobra.Command {
	return []*cobra.Command{
		installCommand(),
		removeCommand(),
		updateCommand(),
		listCommand(),
		searchCommand(),
		infoCommand(),
		cleanCommand(),
		outdatedCommand(),
	}
}

func installCommand() *cobra.Command {
	return &cobra.Command{
		Use:     "install <name>",
		Aliases: []string{"add"},
		Short:   "Install a CLI IR package",
		Args:    cobra.ExactArgs(1),

		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]

			cmd.Printf("Installing %s...\n", name)

			// TODO: manager.Install(name)

			return nil
		},
	}
}

func removeCommand() *cobra.Command {
	return &cobra.Command{
		Use:     "rm <name>",
		Aliases: []string{"remove", "uninstall"},
		Short:   "Remove an installed CLI IR package",
		Args:    cobra.ExactArgs(1),

		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]

			cmd.Printf("Removing %s...\n", name)

			// TODO: manager.Remove(name)

			return nil
		},
	}
}

func updateCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "update [name]",
		Short: "Update CLI IR packages",
		Args:  cobra.MaximumNArgs(1),

		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				cmd.Println("Updating all packages...")
				// TODO: manager.UpdateAll()
				return nil
			}

			cmd.Printf("Updating %s...\n", args[0])
			// TODO: manager.Update(args[0])

			return nil
		},
	}
}

func listCommand() *cobra.Command {
	return &cobra.Command{
		Use:     "ls",
		Aliases: []string{"list"},
		Short:   "List installed CLI IR packages",

		RunE: func(cmd *cobra.Command, args []string) error {
			cmd.Println("Installed packages:")

			// TODO: manager.List()

			return nil
		},
	}
}

func searchCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "search <query>",
		Short: "Search the UniCLI registry",
		Args:  cobra.ExactArgs(1),

		RunE: func(cmd *cobra.Command, args []string) error {
			cmd.Printf("Searching for %q...\n", args[0])

			// TODO: manager.Search(args[0])

			return nil
		},
	}
}

func infoCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "info <name>",
		Short: "Show information about a CLI IR package",
		Args:  cobra.ExactArgs(1),

		RunE: func(cmd *cobra.Command, args []string) error {
			cmd.Printf("Package: %s\n", args[0])

			// TODO: manager.Info(args[0])

			return nil
		},
	}
}

func cleanCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "clean",
		Short: "Clean the local package cache",

		RunE: func(cmd *cobra.Command, args []string) error {
			cmd.Println("Cleaning cache...")

			// TODO: manager.Clean()

			return nil
		},
	}
}

func outdatedCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "outdated",
		Short: "Show packages with available updates",

		RunE: func(cmd *cobra.Command, args []string) error {
			cmd.Println("Checking for outdated packages...")

			// TODO: manager.Outdated()

			return nil
		},
	}
}