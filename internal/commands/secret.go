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

// SecretCmd represents the secret command
var SecretCmd = &cobra.Command{
	Use:     "secret",
	Aliases: []string{"secrets"},
	Short:   "Manage secrets",
	Long:    `List, view, and manage Kubernetes secrets.`,
}

var secretListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all secrets",
	RunE:  runSecretList,
}

var secretGetCmd = &cobra.Command{
	Use:   "get [secret-name]",
	Short: "Get secret details (values hidden by default)",
	Args:  cobra.ExactArgs(1),
	RunE:  runSecretGet,
}

var secretDeleteCmd = &cobra.Command{
	Use:   "delete [secret-name]",
	Short: "Delete a secret",
	Args:  cobra.ExactArgs(1),
	RunE:  runSecretDelete,
}

var (
	showSecretValues bool
)

func init() {
	secretListCmd.Flags().StringVarP(&namespace, "namespace", "n", "default", "Kubernetes namespace")
	secretGetCmd.Flags().StringVarP(&namespace, "namespace", "n", "default", "Kubernetes namespace")
	secretGetCmd.Flags().BoolVar(&showSecretValues, "show-values", false, "Show secret values (base64 decoded)")
	secretDeleteCmd.Flags().StringVarP(&namespace, "namespace", "n", "default", "Kubernetes namespace")

	SecretCmd.AddCommand(secretListCmd)
	SecretCmd.AddCommand(secretGetCmd)
	SecretCmd.AddCommand(secretDeleteCmd)
}

func runSecretList(cmd *cobra.Command, args []string) error {
	client, err := k8s.NewClient()
	if err != nil {
		return fmt.Errorf("failed to create k8s client: %w", err)
	}

	ctx := context.Background()
	secrets, err := client.ListSecrets(ctx, namespace)
	if err != nil {
		return fmt.Errorf("failed to list secrets: %w", err)
	}

	displaySecrets(secrets)
	return nil
}

func runSecretGet(cmd *cobra.Command, args []string) error {
	secretName := args[0]

	client, err := k8s.NewClient()
	if err != nil {
		return fmt.Errorf("failed to create k8s client: %w", err)
	}

	ctx := context.Background()
	secret, err := client.GetSecret(ctx, namespace, secretName)
	if err != nil {
		return fmt.Errorf("failed to get secret: %w", err)
	}

	displaySecretDetail(secret, showSecretValues)
	return nil
}

func runSecretDelete(cmd *cobra.Command, args []string) error {
	secretName := args[0]

	client, err := k8s.NewClient()
	if err != nil {
		return fmt.Errorf("failed to create k8s client: %w", err)
	}

	ctx := context.Background()
	if err := client.DeleteSecret(ctx, namespace, secretName); err != nil {
		return fmt.Errorf("failed to delete secret: %w", err)
	}

	ui.PrintSuccess(fmt.Sprintf("Secret '%s' deleted successfully", secretName))
	return nil
}

func displaySecrets(secrets []k8s.SecretInfo) {
	if len(secrets) == 0 {
		fmt.Println("No secrets found.")
		return
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
	fmt.Fprintf(w, "%s\t%s\t%s\t%s\n",
		ui.Bold_("NAME"),
		ui.Bold_("TYPE"),
		ui.Bold_("DATA"),
		ui.Bold_("AGE"),
	)
	fmt.Fprintln(w, "----\t----\t----\t---")

	for _, secret := range secrets {
		age := time.Since(secret.CreationTime)

		fmt.Fprintf(w, "%s\t%s\t%d\t%s\n",
			secret.Name,
			secret.Type,
			secret.DataCount,
			formatAge(age),
		)
	}

	w.Flush()
	fmt.Printf("\n%s Total secrets: %d\n", ui.IconInfo, len(secrets))
}

func displaySecretDetail(secret *k8s.SecretDetail, showValues bool) {
	fmt.Printf("\n%s Secret: %s\n", ui.IconInfo, ui.Bold_(secret.Name))
	fmt.Println(ui.Bold_("=============="))

	fmt.Printf("\nNamespace: %s\n", secret.Namespace)
	fmt.Printf("Type:      %s\n", secret.Type)
	fmt.Printf("Data count: %d\n", len(secret.Data))

	if len(secret.Data) > 0 {
		fmt.Printf("\nData:\n")
		fmt.Println(ui.Bold_("-----"))
		for key, value := range secret.Data {
			if showValues {
				fmt.Printf("  %s: %s\n", ui.Cyan_(key), value)
			} else {
				fmt.Printf("  %s: %s\n", ui.Cyan_(key), ui.Yellow_("<hidden>"))
			}
		}

		if !showValues {
			fmt.Printf("\n%s Use --show-values to display secret values\n", ui.IconWarning)
		}
	}
}
