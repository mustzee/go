package commands

import (
	"fmt"

	"github.com/mustzee/k8s-manager/pkg/config"
	"github.com/spf13/cobra"
)

// ConfigCmd represents the config command
var ConfigCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage k8s-manager configuration",
	Long:  `Initialize and manage k8s-manager configuration file (.k8smrc).`,
}

var configInitCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize a new config file",
	RunE:  runConfigInit,
}

var configViewCmd = &cobra.Command{
	Use:   "view",
	Short: "View current configuration",
	RunE:  runConfigView,
}

func init() {
	ConfigCmd.AddCommand(configInitCmd)
	ConfigCmd.AddCommand(configViewCmd)
}

func runConfigInit(cmd *cobra.Command, args []string) error {
	if err := config.InitConfig(); err != nil {
		return fmt.Errorf("failed to initialize config: %w", err)
	}

	fmt.Println("✅ Configuration file created successfully!")
	fmt.Println("   Location: ~/.k8smrc")
	fmt.Println("\n   Edit this file to customize:")
	fmt.Println("   - Default namespace")
	fmt.Println("   - Refresh rates")
	fmt.Println("   - Profiles for different environments")
	fmt.Println("   - Command aliases")

	return nil
}

func runConfigView(cmd *cobra.Command, args []string) error {
	cfg, err := config.LoadConfig()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	fmt.Println("Current Configuration:")
	fmt.Println("=====================")
	fmt.Printf("\nDefault Namespace: %s\n", cfg.DefaultNamespace)
	fmt.Printf("Refresh Rate: %d seconds\n", cfg.RefreshRate)
	fmt.Printf("Log Lines: %d\n", cfg.LogLines)

	if len(cfg.Profiles) > 0 {
		fmt.Println("\nProfiles:")
		for name, profile := range cfg.Profiles {
			fmt.Printf("  %s:\n", name)
			fmt.Printf("    Namespace: %s\n", profile.Namespace)
			fmt.Printf("    Context: %s\n", profile.Context)
			fmt.Printf("    Refresh Rate: %d\n", profile.RefreshRate)
		}
	}

	if len(cfg.Aliases) > 0 {
		fmt.Println("\nAliases:")
		for alias, command := range cfg.Aliases {
			fmt.Printf("  %s -> %s\n", alias, command)
		}
	}

	return nil
}
