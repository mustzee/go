package commands

import (
	"context"
	"fmt"

	"github.com/mustzee/k8s-manager/internal/k8s"
	"github.com/spf13/cobra"
)

var (
	replicas   int32
	deployment string
)

// ScaleCmd represents the scale command
var ScaleCmd = &cobra.Command{
	Use:   "scale [deployment-name] --replicas [count]",
	Short: "Auto-scale deployments based on metrics",
	Long:  `Scale deployments manually or set up auto-scaling triggers based on CPU/Memory metrics.`,
	Args:  cobra.ExactArgs(1),
	RunE:  runScale,
}

func init() {
	ScaleCmd.Flags().Int32VarP(&replicas, "replicas", "r", 1, "Number of replicas")
	ScaleCmd.Flags().StringVarP(&namespace, "namespace", "n", "default", "Kubernetes namespace")
	ScaleCmd.MarkFlagRequired("replicas")
}

func runScale(cmd *cobra.Command, args []string) error {
	deployment = args[0]

	client, err := k8s.NewClient()
	if err != nil {
		return fmt.Errorf("failed to create k8s client: %w", err)
	}

	ctx := context.Background()

	if err := client.ScaleDeployment(ctx, namespace, deployment, replicas); err != nil {
		return fmt.Errorf("failed to scale deployment: %w", err)
	}

	fmt.Printf("Successfully scaled deployment '%s' to %d replicas in namespace '%s'\n", deployment, replicas, namespace)
	return nil
}
