package main

import (
	"fmt"
	"os"

	"github.com/mustzee/k8s-manager/internal/commands"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "k8s-manager",
	Short: "A powerful Kubernetes management CLI tool",
	Long: `k8s-manager is a CLI tool for managing Kubernetes clusters.
It provides advanced monitoring, auto-scaling, log analysis, and resource reporting.`,
	Version: "0.3.0",
}

func init() {
	// Add subcommands
	rootCmd.AddCommand(commands.MonitorCmd)
	rootCmd.AddCommand(commands.LogsCmd)
	rootCmd.AddCommand(commands.ReportCmd)
	rootCmd.AddCommand(commands.ScaleCmd)
	rootCmd.AddCommand(commands.EventsCmd)
	rootCmd.AddCommand(commands.HPACmd)
	rootCmd.AddCommand(commands.HealthCmd)
	rootCmd.AddCommand(commands.ContextCmd)
	rootCmd.AddCommand(commands.ConfigCmd)
	rootCmd.AddCommand(commands.DeployCmd)
	rootCmd.AddCommand(commands.ServiceCmd)
	rootCmd.AddCommand(commands.ConfigMapCmd)
	rootCmd.AddCommand(commands.SecretCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
