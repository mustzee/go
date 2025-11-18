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

var (
	namespace   string
	watchMode   bool
	refreshRate int
)

// MonitorCmd represents the monitor command
var MonitorCmd = &cobra.Command{
	Use:   "monitor",
	Short: "Monitor pod and service status",
	Long:  `Monitor the status of pods and services in your Kubernetes cluster in real-time.`,
	RunE:  runMonitor,
}

func init() {
	MonitorCmd.Flags().StringVarP(&namespace, "namespace", "n", "default", "Kubernetes namespace to monitor")
	MonitorCmd.Flags().BoolVarP(&watchMode, "watch", "w", false, "Enable watch mode for continuous monitoring")
	MonitorCmd.Flags().IntVarP(&refreshRate, "refresh", "r", 5, "Refresh rate in seconds (only for watch mode)")
}

func runMonitor(cmd *cobra.Command, args []string) error {
	client, err := k8s.NewClient()
	if err != nil {
		return fmt.Errorf("failed to create k8s client: %w", err)
	}

	ctx := context.Background()

	if watchMode {
		return monitorContinuous(ctx, client)
	}

	return monitorOnce(ctx, client)
}

func monitorOnce(ctx context.Context, client *k8s.Client) error {
	pods, err := client.GetPods(ctx, namespace)
	if err != nil {
		return fmt.Errorf("failed to get pods: %w", err)
	}

	displayPods(pods)
	return nil
}

func monitorContinuous(ctx context.Context, client *k8s.Client) error {
	ticker := time.NewTicker(time.Duration(refreshRate) * time.Second)
	defer ticker.Stop()

	fmt.Printf("Watching pods in namespace '%s' (refresh every %ds, press Ctrl+C to stop)\n\n", namespace, refreshRate)

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			pods, err := client.GetPods(ctx, namespace)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error fetching pods: %v\n", err)
				continue
			}

			// Clear screen
			fmt.Print("\033[H\033[2J")
			fmt.Printf("Last updated: %s | Namespace: %s\n\n", time.Now().Format("15:04:05"), namespace)
			displayPods(pods)
		}
	}
}

func displayPods(pods []k8s.PodInfo) {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)

	// Header with colors
	fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\n",
		ui.Bold_("NAME"),
		ui.Bold_("STATUS"),
		ui.Bold_("READY"),
		ui.Bold_("RESTARTS"),
		ui.Bold_("AGE"),
		ui.Bold_("NODE"),
	)
	fmt.Fprintln(w, "----\t------\t-----\t--------\t---\t----")

	runningCount := 0
	for _, pod := range pods {
		if pod.Status == "Running" {
			runningCount++
		}

		age := time.Since(pod.CreationTime).Round(time.Second)

		// Color status
		statusColored := ui.StatusColor(pod.Status)

		// Color restarts (red if > 0)
		restartsStr := fmt.Sprintf("%d", pod.Restarts)
		if pod.Restarts > 0 {
			restartsStr = ui.Red_(restartsStr)
		}

		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\n",
			pod.Name,
			statusColored,
			pod.Ready,
			restartsStr,
			formatAge(age),
			pod.Node,
		)
	}

	w.Flush()
	fmt.Printf("\n%s Total: %d | %s Running: %d\n",
		ui.IconPod,
		len(pods),
		ui.Green_("●"),
		runningCount,
	)
}

func formatAge(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%ds", int(d.Seconds()))
	} else if d < time.Hour {
		return fmt.Sprintf("%dm", int(d.Minutes()))
	} else if d < 24*time.Hour {
		return fmt.Sprintf("%dh", int(d.Hours()))
	}
	return fmt.Sprintf("%dd", int(d.Hours()/24))
}
