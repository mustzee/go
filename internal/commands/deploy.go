package commands

import (
	"context"
	"fmt"
	"os"
	"text/tabwriter"
	"time"

	"github.com/mustzee/k8s-manager/internal/k8s"
	"github.com/mustzee/k8s-manager/pkg/ui"
	"github.com/spf13/cobra"
)

// DeployCmd represents the deploy command
var DeployCmd = &cobra.Command{
	Use:     "deploy",
	Aliases: []string{"deployment", "deployments"},
	Short:   "Manage deployments",
	Long:    `List, manage, and control deployments including rollout operations.`,
}

var deployListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all deployments",
	RunE:  runDeployList,
}

var deployStatusCmd = &cobra.Command{
	Use:   "status [deployment-name]",
	Short: "Show rollout status of deployment",
	Args:  cobra.ExactArgs(1),
	RunE:  runDeployStatus,
}

var deployHistoryCmd = &cobra.Command{
	Use:   "history [deployment-name]",
	Short: "Show rollout history",
	Args:  cobra.ExactArgs(1),
	RunE:  runDeployHistory,
}

var deployRestartCmd = &cobra.Command{
	Use:   "restart [deployment-name]",
	Short: "Restart a deployment",
	Args:  cobra.ExactArgs(1),
	RunE:  runDeployRestart,
}

var deployUndoCmd = &cobra.Command{
	Use:   "undo [deployment-name]",
	Short: "Undo last rollout",
	Args:  cobra.ExactArgs(1),
	RunE:  runDeployUndo,
}

var deployRollbackCmd = &cobra.Command{
	Use:   "rollback [deployment-name] --revision [number]",
	Short: "Rollback to specific revision",
	Args:  cobra.ExactArgs(1),
	RunE:  runDeployRollback,
}

var (
	deployRevision int64
)

func init() {
	deployListCmd.Flags().StringVarP(&namespace, "namespace", "n", "default", "Kubernetes namespace")
	deployStatusCmd.Flags().StringVarP(&namespace, "namespace", "n", "default", "Kubernetes namespace")
	deployHistoryCmd.Flags().StringVarP(&namespace, "namespace", "n", "default", "Kubernetes namespace")
	deployRestartCmd.Flags().StringVarP(&namespace, "namespace", "n", "default", "Kubernetes namespace")
	deployUndoCmd.Flags().StringVarP(&namespace, "namespace", "n", "default", "Kubernetes namespace")
	deployRollbackCmd.Flags().StringVarP(&namespace, "namespace", "n", "default", "Kubernetes namespace")
	deployRollbackCmd.Flags().Int64Var(&deployRevision, "revision", 0, "Revision number to rollback to")
	deployRollbackCmd.MarkFlagRequired("revision")

	DeployCmd.AddCommand(deployListCmd)
	DeployCmd.AddCommand(deployStatusCmd)
	DeployCmd.AddCommand(deployHistoryCmd)
	DeployCmd.AddCommand(deployRestartCmd)
	DeployCmd.AddCommand(deployUndoCmd)
	DeployCmd.AddCommand(deployRollbackCmd)
}

func runDeployList(cmd *cobra.Command, args []string) error {
	client, err := k8s.NewClient()
	if err != nil {
		return fmt.Errorf("failed to create k8s client: %w", err)
	}

	ctx := context.Background()
	deployments, err := client.ListDeployments(ctx, namespace)
	if err != nil {
		return fmt.Errorf("failed to list deployments: %w", err)
	}

	displayDeployments(deployments)
	return nil
}

func runDeployStatus(cmd *cobra.Command, args []string) error {
	deploymentName := args[0]

	client, err := k8s.NewClient()
	if err != nil {
		return fmt.Errorf("failed to create k8s client: %w", err)
	}

	ctx := context.Background()
	status, err := client.GetDeploymentStatus(ctx, namespace, deploymentName)
	if err != nil {
		return fmt.Errorf("failed to get deployment status: %w", err)
	}

	displayDeploymentStatus(status)
	return nil
}

func runDeployHistory(cmd *cobra.Command, args []string) error {
	deploymentName := args[0]

	client, err := k8s.NewClient()
	if err != nil {
		return fmt.Errorf("failed to create k8s client: %w", err)
	}

	ctx := context.Background()
	history, err := client.GetDeploymentHistory(ctx, namespace, deploymentName)
	if err != nil {
		return fmt.Errorf("failed to get deployment history: %w", err)
	}

	displayDeploymentHistory(deploymentName, history)
	return nil
}

func runDeployRestart(cmd *cobra.Command, args []string) error {
	deploymentName := args[0]

	client, err := k8s.NewClient()
	if err != nil {
		return fmt.Errorf("failed to create k8s client: %w", err)
	}

	ctx := context.Background()
	if err := client.RestartDeployment(ctx, namespace, deploymentName); err != nil {
		return fmt.Errorf("failed to restart deployment: %w", err)
	}

	ui.PrintSuccess(fmt.Sprintf("Deployment '%s' restarted successfully", deploymentName))
	fmt.Println("\nMonitor the rollout with:")
	fmt.Printf("  k8s-manager deploy status %s -n %s\n", deploymentName, namespace)

	return nil
}

func runDeployUndo(cmd *cobra.Command, args []string) error {
	deploymentName := args[0]

	client, err := k8s.NewClient()
	if err != nil {
		return fmt.Errorf("failed to create k8s client: %w", err)
	}

	ctx := context.Background()
	if err := client.UndoDeployment(ctx, namespace, deploymentName); err != nil {
		return fmt.Errorf("failed to undo deployment: %w", err)
	}

	ui.PrintSuccess(fmt.Sprintf("Deployment '%s' rollback initiated", deploymentName))
	return nil
}

func runDeployRollback(cmd *cobra.Command, args []string) error {
	deploymentName := args[0]

	client, err := k8s.NewClient()
	if err != nil {
		return fmt.Errorf("failed to create k8s client: %w", err)
	}

	ctx := context.Background()
	if err := client.RollbackDeployment(ctx, namespace, deploymentName, deployRevision); err != nil {
		return fmt.Errorf("failed to rollback deployment: %w", err)
	}

	ui.PrintSuccess(fmt.Sprintf("Deployment '%s' rolled back to revision %d", deploymentName, deployRevision))
	return nil
}

func displayDeployments(deployments []k8s.DeploymentInfo) {
	if len(deployments) == 0 {
		fmt.Println("No deployments found.")
		return
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
	fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n",
		ui.Bold_("NAME"),
		ui.Bold_("READY"),
		ui.Bold_("UP-TO-DATE"),
		ui.Bold_("AVAILABLE"),
		ui.Bold_("AGE"),
	)
	fmt.Fprintln(w, "----\t-----\t----------\t---------\t---")

	for _, deploy := range deployments {
		ready := fmt.Sprintf("%d/%d", deploy.ReadyReplicas, deploy.Replicas)
		if deploy.ReadyReplicas == deploy.Replicas && deploy.Replicas > 0 {
			ready = ui.Green_(ready)
		} else if deploy.ReadyReplicas == 0 {
			ready = ui.Red_(ready)
		} else {
			ready = ui.Yellow_(ready)
		}

		age := time.Since(deploy.CreationTime)

		fmt.Fprintf(w, "%s\t%s\t%d\t%d\t%s\n",
			deploy.Name,
			ready,
			deploy.UpdatedReplicas,
			deploy.AvailableReplicas,
			formatAge(age),
		)
	}

	w.Flush()
	fmt.Printf("\n%s Total deployments: %d\n", ui.IconPod, len(deployments))
}

func displayDeploymentStatus(status *k8s.DeploymentStatus) {
	fmt.Printf("\n%s Deployment: %s\n", ui.IconPod, ui.Bold_(status.Name))
	fmt.Println(ui.Bold_("==================="))

	// Replicas
	fmt.Printf("\nReplicas:\n")
	fmt.Printf("  Desired:   %d\n", status.Replicas)
	fmt.Printf("  Updated:   %s\n", colorizeNumber(status.UpdatedReplicas, status.Replicas))
	fmt.Printf("  Ready:     %s\n", colorizeNumber(status.ReadyReplicas, status.Replicas))
	fmt.Printf("  Available: %s\n", colorizeNumber(status.AvailableReplicas, status.Replicas))

	// Conditions
	if len(status.Conditions) > 0 {
		fmt.Printf("\nConditions:\n")
		for _, cond := range status.Conditions {
			icon := ui.IconSuccess
			if cond.Status != "True" {
				icon = ui.IconWarning
			}
			fmt.Printf("  %s %s: %s\n", icon, cond.Type, cond.Status)
			if cond.Message != "" {
				fmt.Printf("     %s\n", cond.Message)
			}
		}
	}

	// Strategy
	fmt.Printf("\nStrategy: %s\n", status.Strategy)
	if status.Strategy == "RollingUpdate" {
		fmt.Printf("  Max Unavailable: %s\n", status.MaxUnavailable)
		fmt.Printf("  Max Surge:       %s\n", status.MaxSurge)
	}
}

func displayDeploymentHistory(name string, history []k8s.RevisionInfo) {
	if len(history) == 0 {
		fmt.Println("No revision history found.")
		return
	}

	fmt.Printf("\n%s Deployment History: %s\n\n", ui.IconInfo, ui.Bold_(name))

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
	fmt.Fprintf(w, "%s\t%s\t%s\n",
		ui.Bold_("REVISION"),
		ui.Bold_("CHANGE-CAUSE"),
		ui.Bold_("AGE"),
	)
	fmt.Fprintln(w, "--------\t------------\t---")

	for _, rev := range history {
		changeCause := rev.ChangeCause
		if changeCause == "" {
			changeCause = "<none>"
		}

		age := time.Since(rev.CreationTime)

		fmt.Fprintf(w, "%d\t%s\t%s\n",
			rev.Revision,
			changeCause,
			formatAge(age),
		)
	}

	w.Flush()
	fmt.Printf("\n%s Total revisions: %d\n", ui.IconInfo, len(history))
}

func colorizeNumber(current, desired int32) string {
	s := fmt.Sprintf("%d", current)
	if current == desired {
		return ui.Green_(s)
	} else if current == 0 {
		return ui.Red_(s)
	}
	return ui.Yellow_(s)
}
