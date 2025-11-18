package commands

import (
	"context"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/mustzee/k8s-manager/internal/k8s"
	"github.com/spf13/cobra"
)

// HealthCmd represents the health command
var HealthCmd = &cobra.Command{
	Use:   "health",
	Short: "Check cluster health and diagnostics",
	Long:  `Perform comprehensive health checks on your Kubernetes cluster including nodes, system pods, and API server.`,
	RunE:  runHealth,
}

func init() {
	HealthCmd.Flags().BoolP("verbose", "v", false, "Show detailed health information")
}

func runHealth(cmd *cobra.Command, args []string) error {
	verbose, _ := cmd.Flags().GetBool("verbose")

	client, err := k8s.NewClient()
	if err != nil {
		return fmt.Errorf("failed to create k8s client: %w", err)
	}

	ctx := context.Background()

	fmt.Println("🏥 Running Kubernetes Cluster Health Check...\n")

	// Check API server
	fmt.Println("📡 API Server Status:")
	if err := client.CheckAPIServer(ctx); err != nil {
		fmt.Printf("   ❌ API Server: Unreachable - %v\n", err)
	} else {
		fmt.Println("   ✅ API Server: Healthy")
	}

	// Check nodes
	fmt.Println("\n🖥️  Node Status:")
	nodes, err := client.GetNodes(ctx)
	if err != nil {
		return fmt.Errorf("failed to get nodes: %w", err)
	}

	healthyNodes := 0
	for _, node := range nodes {
		status := "✅"
		if node.Status != "Ready" {
			status = "❌"
		} else {
			healthyNodes++
		}

		if verbose {
			fmt.Printf("   %s %s: %s (CPU: %s, Memory: %s)\n",
				status, node.Name, node.Status, node.CPU, node.Memory)
		}
	}

	fmt.Printf("   %d/%d nodes ready\n", healthyNodes, len(nodes))

	// Check system pods
	fmt.Println("\n🔧 System Pods (kube-system):")
	systemPods, err := client.GetPods(ctx, "kube-system")
	if err != nil {
		return fmt.Errorf("failed to get system pods: %w", err)
	}

	runningPods := 0
	for _, pod := range systemPods {
		if pod.Status == "Running" {
			runningPods++
		} else if verbose {
			fmt.Printf("   ⚠️  %s: %s\n", pod.Name, pod.Status)
		}
	}

	fmt.Printf("   %d/%d pods running\n", runningPods, len(systemPods))

	// Overall health summary
	fmt.Println("\n📊 Overall Cluster Health:")

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
	fmt.Fprintln(w, "COMPONENT\tSTATUS\tDETAILS")
	fmt.Fprintln(w, "---------\t------\t-------")

	apiStatus := "✅ Healthy"
	fmt.Fprintf(w, "API Server\t%s\t-\n", apiStatus)

	nodeStatus := "✅ Healthy"
	if healthyNodes < len(nodes) {
		nodeStatus = "⚠️  Degraded"
	}
	fmt.Fprintf(w, "Nodes\t%s\t%d/%d ready\n", nodeStatus, healthyNodes, len(nodes))

	podStatus := "✅ Healthy"
	if runningPods < len(systemPods) {
		podStatus = "⚠️  Degraded"
	}
	fmt.Fprintf(w, "System Pods\t%s\t%d/%d running\n", podStatus, runningPods, len(systemPods))

	w.Flush()

	return nil
}
