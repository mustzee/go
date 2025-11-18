package commands

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/mustzee/k8s-manager/internal/k8s"
	"github.com/spf13/cobra"
)

// ContextCmd represents the context command
var ContextCmd = &cobra.Command{
	Use:   "context",
	Short: "Manage Kubernetes contexts",
	Long:  `List, switch, and manage Kubernetes contexts for multi-cluster operations.`,
}

var contextListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all available contexts",
	RunE:  runContextList,
}

var contextUseCmd = &cobra.Command{
	Use:   "use [context-name]",
	Short: "Switch to a different context",
	Args:  cobra.ExactArgs(1),
	RunE:  runContextUse,
}

var contextCurrentCmd = &cobra.Command{
	Use:   "current",
	Short: "Show current context",
	RunE:  runContextCurrent,
}

func init() {
	ContextCmd.AddCommand(contextListCmd)
	ContextCmd.AddCommand(contextUseCmd)
	ContextCmd.AddCommand(contextCurrentCmd)
}

func runContextList(cmd *cobra.Command, args []string) error {
	client, err := k8s.NewClient()
	if err != nil {
		return fmt.Errorf("failed to create k8s client: %w", err)
	}

	contexts, currentContext, err := client.ListContexts()
	if err != nil {
		return fmt.Errorf("failed to list contexts: %w", err)
	}

	displayContexts(contexts, currentContext)
	return nil
}

func runContextUse(cmd *cobra.Command, args []string) error {
	contextName := args[0]

	client, err := k8s.NewClient()
	if err != nil {
		return fmt.Errorf("failed to create k8s client: %w", err)
	}

	if err := client.SwitchContext(contextName); err != nil {
		return fmt.Errorf("failed to switch context: %w", err)
	}

	fmt.Printf("✅ Switched to context '%s'\n", contextName)
	return nil
}

func runContextCurrent(cmd *cobra.Command, args []string) error {
	client, err := k8s.NewClient()
	if err != nil {
		return fmt.Errorf("failed to create k8s client: %w", err)
	}

	_, currentContext, err := client.ListContexts()
	if err != nil {
		return fmt.Errorf("failed to get current context: %w", err)
	}

	fmt.Printf("Current context: %s\n", currentContext)
	return nil
}

func displayContexts(contexts []k8s.ContextInfo, currentContext string) {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
	fmt.Fprintln(w, "CURRENT\tNAME\tCLUSTER\tUSER")
	fmt.Fprintln(w, "-------\t----\t-------\t----")

	for _, ctx := range contexts {
		current := " "
		if ctx.Name == currentContext {
			current = "*"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\n",
			current,
			ctx.Name,
			ctx.Cluster,
			ctx.User,
		)
	}

	w.Flush()
	fmt.Printf("\nTotal contexts: %d\n", len(contexts))
}
