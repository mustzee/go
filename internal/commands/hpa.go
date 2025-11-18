package commands

import (
	"context"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/mustzee/k8s-manager/internal/k8s"
	"github.com/spf13/cobra"
)

var (
	hpaName      string
	hpaMinReps   int32
	hpaMaxReps   int32
	hpaCPUTarget int32
)

// HPACmd represents the hpa command
var HPACmd = &cobra.Command{
	Use:   "hpa",
	Short: "Manage Horizontal Pod Autoscalers",
	Long:  `Create, list, and manage Horizontal Pod Autoscalers for automatic scaling based on metrics.`,
}

var hpaListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all HPAs in namespace",
	RunE:  runHPAList,
}

var hpaCreateCmd = &cobra.Command{
	Use:   "create [deployment-name]",
	Short: "Create an HPA for a deployment",
	Args:  cobra.ExactArgs(1),
	RunE:  runHPACreate,
}

var hpaDeleteCmd = &cobra.Command{
	Use:   "delete [hpa-name]",
	Short: "Delete an HPA",
	Args:  cobra.ExactArgs(1),
	RunE:  runHPADelete,
}

func init() {
	// List command flags
	hpaListCmd.Flags().StringVarP(&namespace, "namespace", "n", "default", "Kubernetes namespace")

	// Create command flags
	hpaCreateCmd.Flags().StringVarP(&namespace, "namespace", "n", "default", "Kubernetes namespace")
	hpaCreateCmd.Flags().Int32Var(&hpaMinReps, "min", 1, "Minimum number of replicas")
	hpaCreateCmd.Flags().Int32Var(&hpaMaxReps, "max", 10, "Maximum number of replicas")
	hpaCreateCmd.Flags().Int32Var(&hpaCPUTarget, "cpu-percent", 80, "Target CPU utilization percentage")

	// Delete command flags
	hpaDeleteCmd.Flags().StringVarP(&namespace, "namespace", "n", "default", "Kubernetes namespace")

	HPACmd.AddCommand(hpaListCmd)
	HPACmd.AddCommand(hpaCreateCmd)
	HPACmd.AddCommand(hpaDeleteCmd)
}

func runHPAList(cmd *cobra.Command, args []string) error {
	client, err := k8s.NewClient()
	if err != nil {
		return fmt.Errorf("failed to create k8s client: %w", err)
	}

	ctx := context.Background()
	hpas, err := client.ListHPAs(ctx, namespace)
	if err != nil {
		return fmt.Errorf("failed to list HPAs: %w", err)
	}

	displayHPAs(hpas)
	return nil
}

func runHPACreate(cmd *cobra.Command, args []string) error {
	deploymentName := args[0]

	client, err := k8s.NewClient()
	if err != nil {
		return fmt.Errorf("failed to create k8s client: %w", err)
	}

	ctx := context.Background()
	hpaName, err := client.CreateHPA(ctx, namespace, deploymentName, hpaMinReps, hpaMaxReps, hpaCPUTarget)
	if err != nil {
		return fmt.Errorf("failed to create HPA: %w", err)
	}

	fmt.Printf("✅ Successfully created HPA '%s' for deployment '%s'\n", hpaName, deploymentName)
	fmt.Printf("   Min replicas: %d\n", hpaMinReps)
	fmt.Printf("   Max replicas: %d\n", hpaMaxReps)
	fmt.Printf("   Target CPU: %d%%\n", hpaCPUTarget)

	return nil
}

func runHPADelete(cmd *cobra.Command, args []string) error {
	hpaName = args[0]

	client, err := k8s.NewClient()
	if err != nil {
		return fmt.Errorf("failed to create k8s client: %w", err)
	}

	ctx := context.Background()
	if err := client.DeleteHPA(ctx, namespace, hpaName); err != nil {
		return fmt.Errorf("failed to delete HPA: %w", err)
	}

	fmt.Printf("✅ Successfully deleted HPA '%s'\n", hpaName)
	return nil
}

func displayHPAs(hpas []k8s.HPAInfo) {
	if len(hpas) == 0 {
		fmt.Println("No HPAs found in namespace.")
		return
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
	fmt.Fprintln(w, "NAME\tDEPLOYMENT\tMIN\tMAX\tCURRENT\tTARGET CPU\tSTATUS")
	fmt.Fprintln(w, "----\t----------\t---\t---\t-------\t----------\t------")

	for _, hpa := range hpas {
		fmt.Fprintf(w, "%s\t%s\t%d\t%d\t%d\t%s\t%s\n",
			hpa.Name,
			hpa.TargetRef,
			hpa.MinReplicas,
			hpa.MaxReplicas,
			hpa.CurrentReplicas,
			hpa.TargetCPU,
			hpa.Status,
		)
	}

	w.Flush()
	fmt.Printf("\nTotal HPAs: %d\n", len(hpas))
}
