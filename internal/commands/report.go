package commands

import (
	"context"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/mustzee/k8s-manager/internal/k8s"
	"github.com/spf13/cobra"
)

// ReportCmd represents the report command
var ReportCmd = &cobra.Command{
	Use:   "report",
	Short: "Generate resource usage reports",
	Long:  `Generate comprehensive reports on cluster resource usage including CPU, memory, and storage.`,
	RunE:  runReport,
}

func init() {
	ReportCmd.Flags().StringVarP(&namespace, "namespace", "n", "default", "Kubernetes namespace")
}

func runReport(cmd *cobra.Command, args []string) error {
	client, err := k8s.NewClient()
	if err != nil {
		return fmt.Errorf("failed to create k8s client: %w", err)
	}

	ctx := context.Background()

	metrics, err := client.GetResourceMetrics(ctx, namespace)
	if err != nil {
		return fmt.Errorf("failed to get resource metrics: %w", err)
	}

	displayMetrics(metrics)
	return nil
}

func displayMetrics(metrics []k8s.ResourceMetric) {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)

	fmt.Println("Resource Usage Report")
	fmt.Println("=====================\n")

	fmt.Fprintln(w, "POD\tCPU\tMEMORY\tSTORAGE")
	fmt.Fprintln(w, "---\t---\t------\t-------")

	for _, metric := range metrics {
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\n",
			metric.PodName,
			metric.CPU,
			metric.Memory,
			metric.Storage,
		)
	}

	w.Flush()
	fmt.Printf("\nTotal pods monitored: %d\n", len(metrics))
}
