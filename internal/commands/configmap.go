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

// ConfigMapCmd represents the configmap command
var ConfigMapCmd = &cobra.Command{
	Use:     "configmap",
	Aliases: []string{"cm", "configmaps"},
	Short:   "Manage ConfigMaps",
	Long:    `List, view, and manage Kubernetes ConfigMaps.`,
}

var configmapListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all ConfigMaps",
	RunE:  runConfigMapList,
}

var configmapGetCmd = &cobra.Command{
	Use:   "get [configmap-name]",
	Short: "Get ConfigMap details",
	Args:  cobra.ExactArgs(1),
	RunE:  runConfigMapGet,
}

var configmapDeleteCmd = &cobra.Command{
	Use:   "delete [configmap-name]",
	Short: "Delete a ConfigMap",
	Args:  cobra.ExactArgs(1),
	RunE:  runConfigMapDelete,
}

func init() {
	configmapListCmd.Flags().StringVarP(&namespace, "namespace", "n", "default", "Kubernetes namespace")
	configmapGetCmd.Flags().StringVarP(&namespace, "namespace", "n", "default", "Kubernetes namespace")
	configmapDeleteCmd.Flags().StringVarP(&namespace, "namespace", "n", "default", "Kubernetes namespace")

	ConfigMapCmd.AddCommand(configmapListCmd)
	ConfigMapCmd.AddCommand(configmapGetCmd)
	ConfigMapCmd.AddCommand(configmapDeleteCmd)
}

func runConfigMapList(cmd *cobra.Command, args []string) error {
	client, err := k8s.NewClient()
	if err != nil {
		return fmt.Errorf("failed to create k8s client: %w", err)
	}

	ctx := context.Background()
	configmaps, err := client.ListConfigMaps(ctx, namespace)
	if err != nil {
		return fmt.Errorf("failed to list configmaps: %w", err)
	}

	displayConfigMaps(configmaps)
	return nil
}

func runConfigMapGet(cmd *cobra.Command, args []string) error {
	configmapName := args[0]

	client, err := k8s.NewClient()
	if err != nil {
		return fmt.Errorf("failed to create k8s client: %w", err)
	}

	ctx := context.Background()
	cm, err := client.GetConfigMap(ctx, namespace, configmapName)
	if err != nil {
		return fmt.Errorf("failed to get configmap: %w", err)
	}

	displayConfigMapDetail(cm)
	return nil
}

func runConfigMapDelete(cmd *cobra.Command, args []string) error {
	configmapName := args[0]

	client, err := k8s.NewClient()
	if err != nil {
		return fmt.Errorf("failed to create k8s client: %w", err)
	}

	ctx := context.Background()
	if err := client.DeleteConfigMap(ctx, namespace, configmapName); err != nil {
		return fmt.Errorf("failed to delete configmap: %w", err)
	}

	ui.PrintSuccess(fmt.Sprintf("ConfigMap '%s' deleted successfully", configmapName))
	return nil
}

func displayConfigMaps(configmaps []k8s.ConfigMapInfo) {
	if len(configmaps) == 0 {
		fmt.Println("No ConfigMaps found.")
		return
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
	fmt.Fprintf(w, "%s\t%s\t%s\n",
		ui.Bold_("NAME"),
		ui.Bold_("DATA"),
		ui.Bold_("AGE"),
	)
	fmt.Fprintln(w, "----\t----\t---")

	for _, cm := range configmaps {
		age := time.Since(cm.CreationTime)

		fmt.Fprintf(w, "%s\t%d\t%s\n",
			cm.Name,
			cm.DataCount,
			formatAge(age),
		)
	}

	w.Flush()
	fmt.Printf("\n%s Total ConfigMaps: %d\n", ui.IconInfo, len(configmaps))
}

func displayConfigMapDetail(cm *k8s.ConfigMapDetail) {
	fmt.Printf("\n%s ConfigMap: %s\n", ui.IconInfo, ui.Bold_(cm.Name))
	fmt.Println(ui.Bold_("==================="))

	fmt.Printf("\nNamespace: %s\n", cm.Namespace)
	fmt.Printf("Data count: %d\n", len(cm.Data))

	if len(cm.Data) > 0 {
		fmt.Printf("\nData:\n")
		fmt.Println(ui.Bold_("-----"))
		for key, value := range cm.Data {
			fmt.Printf("\n%s:\n", ui.Cyan_(key))
			fmt.Println(value)
		}
	}
}
