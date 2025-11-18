package commands

import (
	"context"
	"fmt"

	"github.com/mustzee/k8s-manager/internal/k8s"
	"github.com/spf13/cobra"
)

var (
	follow     bool
	tailLines  int64
	logPodName string
)

// LogsCmd represents the logs command
var LogsCmd = &cobra.Command{
	Use:   "logs [pod-name]",
	Short: "Collect and analyze pod logs",
	Long:  `Collect logs from pods with advanced filtering and analysis capabilities.`,
	Args:  cobra.ExactArgs(1),
	RunE:  runLogs,
}

func init() {
	LogsCmd.Flags().BoolVarP(&follow, "follow", "f", false, "Follow log output")
	LogsCmd.Flags().Int64VarP(&tailLines, "tail", "t", 100, "Number of lines to show from the end of the logs")
	LogsCmd.Flags().StringVarP(&namespace, "namespace", "n", "default", "Kubernetes namespace")
}

func runLogs(cmd *cobra.Command, args []string) error {
	logPodName = args[0]

	client, err := k8s.NewClient()
	if err != nil {
		return fmt.Errorf("failed to create k8s client: %w", err)
	}

	ctx := context.Background()

	logs, err := client.GetPodLogs(ctx, namespace, logPodName, tailLines, follow)
	if err != nil {
		return fmt.Errorf("failed to get logs: %w", err)
	}

	fmt.Print(logs)
	return nil
}
