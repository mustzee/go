package commands

import (
	"context"
	"fmt"
	"os"
	"text/tabwriter"
	"time"

	"github.com/mustzee/k8s-manager/internal/k8s"
	"github.com/spf13/cobra"
)

var (
	eventWatch    bool
	eventTypes    []string
	eventDuration int
)

// EventsCmd represents the events command
var EventsCmd = &cobra.Command{
	Use:   "events",
	Short: "Monitor and analyze Kubernetes events",
	Long:  `Watch Kubernetes events in real-time with filtering options for troubleshooting.`,
	RunE:  runEvents,
}

func init() {
	EventsCmd.Flags().StringVarP(&namespace, "namespace", "n", "default", "Kubernetes namespace")
	EventsCmd.Flags().BoolVarP(&eventWatch, "watch", "w", false, "Watch events in real-time")
	EventsCmd.Flags().StringSliceVarP(&eventTypes, "types", "t", []string{}, "Filter by event types (Warning,Normal)")
	EventsCmd.Flags().IntVarP(&eventDuration, "since", "s", 30, "Show events from last N minutes")
}

func runEvents(cmd *cobra.Command, args []string) error {
	client, err := k8s.NewClient()
	if err != nil {
		return fmt.Errorf("failed to create k8s client: %w", err)
	}

	ctx := context.Background()

	if eventWatch {
		return watchEvents(ctx, client)
	}

	return showEvents(ctx, client)
}

func showEvents(ctx context.Context, client *k8s.Client) error {
	since := time.Now().Add(-time.Duration(eventDuration) * time.Minute)
	events, err := client.GetEvents(ctx, namespace, since)
	if err != nil {
		return fmt.Errorf("failed to get events: %w", err)
	}

	displayEvents(events)
	return nil
}

func watchEvents(ctx context.Context, client *k8s.Client) error {
	fmt.Printf("Watching events in namespace '%s' (press Ctrl+C to stop)...\n\n", namespace)

	eventChan, err := client.WatchEvents(ctx, namespace)
	if err != nil {
		return fmt.Errorf("failed to watch events: %w", err)
	}

	for event := range eventChan {
		// Filter by type if specified
		if len(eventTypes) > 0 {
			match := false
			for _, t := range eventTypes {
				if event.Type == t {
					match = true
					break
				}
			}
			if !match {
				continue
			}
		}

		icon := "ℹ️ "
		if event.Type == "Warning" {
			icon = "⚠️ "
		} else if event.Type == "Error" {
			icon = "❌"
		}

		timestamp := event.Timestamp.Format("15:04:05")
		fmt.Printf("[%s] %s %s/%s: %s - %s\n",
			timestamp,
			icon,
			event.Type,
			event.Reason,
			event.InvolvedObject,
			event.Message,
		)
	}

	return nil
}

func displayEvents(events []k8s.EventInfo) {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
	fmt.Fprintln(w, "TIME\tTYPE\tREASON\tOBJECT\tMESSAGE")
	fmt.Fprintln(w, "----\t----\t------\t------\t-------")

	for _, event := range events {
		age := time.Since(event.Timestamp)
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n",
			formatAge(age)+" ago",
			event.Type,
			event.Reason,
			event.InvolvedObject,
			truncateString(event.Message, 60),
		)
	}

	w.Flush()
	fmt.Printf("\nTotal events: %d\n", len(events))
}

func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}
