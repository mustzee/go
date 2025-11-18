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
	Version: "0.1.0",
}

func init() {
	// Add subcommands
	rootCmd.AddCommand(commands.MonitorCmd)
	rootCmd.AddCommand(commands.LogsCmd)
	rootCmd.AddCommand(commands.ReportCmd)
	rootCmd.AddCommand(commands.ScaleCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
