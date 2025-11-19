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

// ServiceCmd represents the service command
var ServiceCmd = &cobra.Command{
	Use:     "service",
	Aliases: []string{"svc", "services"},
	Short:   "Manage services",
	Long:    `List and manage Kubernetes services.`,
}

var serviceListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all services",
	RunE:  runServiceList,
}

var serviceDescribeCmd = &cobra.Command{
	Use:   "describe [service-name]",
	Short: "Describe a service",
	Args:  cobra.ExactArgs(1),
	RunE:  runServiceDescribe,
}

func init() {
	serviceListCmd.Flags().StringVarP(&namespace, "namespace", "n", "default", "Kubernetes namespace")
	serviceDescribeCmd.Flags().StringVarP(&namespace, "namespace", "n", "default", "Kubernetes namespace")

	ServiceCmd.AddCommand(serviceListCmd)
	ServiceCmd.AddCommand(serviceDescribeCmd)
}

func runServiceList(cmd *cobra.Command, args []string) error {
	client, err := k8s.NewClient()
	if err != nil {
		return fmt.Errorf("failed to create k8s client: %w", err)
	}

	ctx := context.Background()
	services, err := client.ListServices(ctx, namespace)
	if err != nil {
		return fmt.Errorf("failed to list services: %w", err)
	}

	displayServices(services)
	return nil
}

func runServiceDescribe(cmd *cobra.Command, args []string) error {
	serviceName := args[0]

	client, err := k8s.NewClient()
	if err != nil {
		return fmt.Errorf("failed to create k8s client: %w", err)
	}

	ctx := context.Background()
	service, err := client.GetService(ctx, namespace, serviceName)
	if err != nil {
		return fmt.Errorf("failed to get service: %w", err)
	}

	displayServiceDetails(service)
	return nil
}

func displayServices(services []k8s.ServiceInfo) {
	if len(services) == 0 {
		fmt.Println("No services found.")
		return
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
	fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\n",
		ui.Bold_("NAME"),
		ui.Bold_("TYPE"),
		ui.Bold_("CLUSTER-IP"),
		ui.Bold_("EXTERNAL-IP"),
		ui.Bold_("PORT(S)"),
		ui.Bold_("AGE"),
	)
	fmt.Fprintln(w, "----\t----\t----------\t-----------\t-------\t---")

	for _, svc := range services {
		externalIP := svc.ExternalIP
		if externalIP == "" {
			externalIP = "<none>"
		}

		age := time.Since(svc.CreationTime)

		// Color type
		typeColored := svc.Type
		if svc.Type == "LoadBalancer" {
			typeColored = ui.Cyan_(svc.Type)
		} else if svc.Type == "NodePort" {
			typeColored = ui.Yellow_(svc.Type)
		}

		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\n",
			svc.Name,
			typeColored,
			svc.ClusterIP,
			externalIP,
			svc.Ports,
			formatAge(age),
		)
	}

	w.Flush()
	fmt.Printf("\n%s Total services: %d\n", ui.IconInfo, len(services))
}

func displayServiceDetails(svc *k8s.ServiceDetail) {
	fmt.Printf("\n%s Service: %s\n", ui.IconInfo, ui.Bold_(svc.Name))
	fmt.Println(ui.Bold_("================"))

	fmt.Printf("\nNamespace:   %s\n", svc.Namespace)
	fmt.Printf("Type:        %s\n", svc.Type)
	fmt.Printf("Cluster IP:  %s\n", svc.ClusterIP)

	if svc.ExternalIP != "" {
		fmt.Printf("External IP: %s\n", svc.ExternalIP)
	}

	if len(svc.Ports) > 0 {
		fmt.Printf("\nPorts:\n")
		for _, port := range svc.Ports {
			if port.NodePort > 0 {
				fmt.Printf("  %s %d:%d/%s\n", port.Name, port.Port, port.NodePort, port.Protocol)
			} else {
				fmt.Printf("  %s %d/%s\n", port.Name, port.Port, port.Protocol)
			}
		}
	}

	if len(svc.Selector) > 0 {
		fmt.Printf("\nSelector:\n")
		for k, v := range svc.Selector {
			fmt.Printf("  %s=%s\n", k, v)
		}
	}

	if len(svc.Endpoints) > 0 {
		fmt.Printf("\nEndpoints: %s\n", svc.Endpoints)
	}
}
