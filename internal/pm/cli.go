package pm

import (
	"github.com/VarunSharma3520/unicli/internal/config"
	"github.com/spf13/cobra"
)

// Commands returns the package manager commands backed by one configuration.
func Commands(settings []config.Env) ([]*cobra.Command, error) {
	m, err := New(settings)
	if err != nil {
		return nil, err
	}
	return []*cobra.Command{
		{
			Use: "install <name>", Aliases: []string{"add"}, Short: "Install a CLI IR package", Args: cobra.ExactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				if err := m.Install(args[0]); err != nil {
					return err
				}
				cmd.Printf("Installed %s\n", args[0])
				return nil
			},
		},
		{
			Use: "rm <name>", Aliases: []string{"remove", "uninstall"}, Short: "Remove an installed CLI IR package", Args: cobra.ExactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				if err := m.Remove(args[0]); err != nil {
					return err
				}
				cmd.Printf("Removed %s\n", args[0])
				return nil
			},
		},
		{
			Use: "update [name]", Short: "Update CLI IR packages", Args: cobra.MaximumNArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				if len(args) == 1 {
					updated, err := m.Update(args[0])
					if err != nil {
						return err
					}
					if updated {
						cmd.Printf("Updated %s\n", args[0])
					} else {
						cmd.Printf("%s is up to date\n", args[0])
					}
					return nil
				}
				updated, err := m.UpdateAll()
				if err != nil {
					return err
				}
				for _, name := range updated {
					cmd.Printf("Updated %s\n", name)
				}
				if len(updated) == 0 {
					cmd.Println("All packages are up to date")
				}
				return nil
			},
		},
		{
			Use: "ls", Aliases: []string{"list"}, Short: "List installed CLI IR packages", Args: cobra.NoArgs,
			RunE: func(cmd *cobra.Command, _ []string) error {
				packages, err := m.List()
				if err != nil {
					return err
				}
				if len(packages) == 0 {
					cmd.Println("No packages installed")
				}
				for _, p := range packages {
					cmd.Printf("%s\t%s\t%s\n", p.Name, p.Version, p.Description)
				}
				return nil
			},
		},
		{
			Use: "search <query>", Short: "Search the UniCLI registry", Args: cobra.ExactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				packages, err := m.Search(args[0])
				if err != nil {
					return err
				}
				if len(packages) == 0 {
					cmd.Println("No matching packages")
				}
				for _, p := range packages {
					cmd.Printf("%s\t%s\t%s\n", p.Name, p.Version, p.Description)
				}
				return nil
			},
		},
		{
			Use: "info <name>", Short: "Show information about a CLI IR package", Args: cobra.ExactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				info, err := m.Info(args[0])
				if err != nil {
					return err
				}
				cmd.Printf("Name: %s\nVersion: %s\nDescription: %s\nInstalled: %t\n", info.Manifest.Name, info.Manifest.Version, info.Manifest.Description, info.Installed)
				if info.Manifest.Author != "" {
					cmd.Printf("Author: %s\n", info.Manifest.Author)
				}
				return nil
			},
		},
		{
			Use: "clean", Short: "Clean the local package cache", Args: cobra.NoArgs,
			RunE: func(cmd *cobra.Command, _ []string) error {
				if err := m.Clean(); err != nil {
					return err
				}
				cmd.Println("Cache cleaned")
				return nil
			},
		},
		{
			Use: "outdated", Short: "Show packages with available updates", Args: cobra.NoArgs,
			RunE: func(cmd *cobra.Command, _ []string) error {
				packages, err := m.Outdated()
				if err != nil {
					return err
				}
				if len(packages) == 0 {
					cmd.Println("All packages are up to date")
				}
				for _, p := range packages {
					cmd.Printf("%s\t%s -> %s\n", p.Name, p.Installed, p.Available)
				}
				return nil
			},
		},
	}, nil
}
