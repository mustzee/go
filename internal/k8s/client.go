package k8s

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"time"

	autoscalingv2 "k8s.io/api/autoscaling/v2"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/watch"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/util/homedir"
)

// Client wraps the Kubernetes clientset
type Client struct {
	clientset  *kubernetes.Clientset
	kubeconfig string
}

// PodInfo contains essential pod information
type PodInfo struct {
	Name         string
	Namespace    string
	Status       string
	Ready        string
	Restarts     int32
	Age          time.Duration
	CreationTime time.Time
	Node         string
}

// ResourceMetric contains resource usage information
type ResourceMetric struct {
	PodName string
	CPU     string
	Memory  string
	Storage string
}

// EventInfo contains event information
type EventInfo struct {
	Type           string
	Reason         string
	Message        string
	InvolvedObject string
	Timestamp      time.Time
}

// HPAInfo contains HPA information
type HPAInfo struct {
	Name            string
	Namespace       string
	TargetRef       string
	MinReplicas     int32
	MaxReplicas     int32
	CurrentReplicas int32
	TargetCPU       string
	Status          string
}

// NodeInfo contains node information
type NodeInfo struct {
	Name   string
	Status string
	CPU    string
	Memory string
	Age    time.Duration
}

// ContextInfo contains context information
type ContextInfo struct {
	Name    string
	Cluster string
	User    string
}

// NewClient creates a new Kubernetes client
func NewClient() (*Client, error) {
	// Use kubeconfig from home directory
	var kubeconfig string
	if home := homedir.HomeDir(); home != "" {
		kubeconfig = filepath.Join(home, ".kube", "config")
	}

	// Build config from kubeconfig file
	config, err := clientcmd.BuildConfigFromFlags("", kubeconfig)
	if err != nil {
		return nil, fmt.Errorf("failed to build config: %w", err)
	}

	// Create clientset
	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create clientset: %w", err)
	}

	return &Client{
		clientset:  clientset,
		kubeconfig: kubeconfig,
	}, nil
}

// GetPods retrieves all pods in a namespace
func (c *Client) GetPods(ctx context.Context, namespace string) ([]PodInfo, error) {
	pods, err := c.clientset.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to list pods: %w", err)
	}

	var podInfos []PodInfo
	for _, pod := range pods.Items {
		podInfo := PodInfo{
			Name:         pod.Name,
			Namespace:    pod.Namespace,
			Status:       string(pod.Status.Phase),
			Ready:        getPodReadyStatus(&pod),
			Restarts:     getPodRestartCount(&pod),
			CreationTime: pod.CreationTimestamp.Time,
			Age:          time.Since(pod.CreationTimestamp.Time),
			Node:         pod.Spec.NodeName,
		}
		podInfos = append(podInfos, podInfo)
	}

	return podInfos, nil
}

// GetPodLogs retrieves logs from a specific pod
func (c *Client) GetPodLogs(ctx context.Context, namespace, podName string, tailLines int64, follow bool) (string, error) {
	podLogOpts := corev1.PodLogOptions{
		TailLines: &tailLines,
		Follow:    follow,
	}

	req := c.clientset.CoreV1().Pods(namespace).GetLogs(podName, &podLogOpts)
	podLogs, err := req.Stream(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to open log stream: %w", err)
	}
	defer podLogs.Close()

	buf, err := io.ReadAll(podLogs)
	if err != nil {
		return "", fmt.Errorf("failed to read logs: %w", err)
	}

	return string(buf), nil
}

// ScaleDeployment scales a deployment to the specified number of replicas
func (c *Client) ScaleDeployment(ctx context.Context, namespace, deploymentName string, replicas int32) error {
	deploymentsClient := c.clientset.AppsV1().Deployments(namespace)

	// Get the current deployment
	deployment, err := deploymentsClient.Get(ctx, deploymentName, metav1.GetOptions{})
	if err != nil {
		return fmt.Errorf("failed to get deployment: %w", err)
	}

	// Update replicas
	deployment.Spec.Replicas = &replicas

	// Update the deployment
	_, err = deploymentsClient.Update(ctx, deployment, metav1.UpdateOptions{})
	if err != nil {
		return fmt.Errorf("failed to update deployment: %w", err)
	}

	return nil
}

// GetResourceMetrics retrieves resource metrics for pods
func (c *Client) GetResourceMetrics(ctx context.Context, namespace string) ([]ResourceMetric, error) {
	pods, err := c.clientset.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to list pods: %w", err)
	}

	var metrics []ResourceMetric
	for _, pod := range pods.Items {
		metric := ResourceMetric{
			PodName: pod.Name,
			CPU:     getResourceRequest(&pod, corev1.ResourceCPU),
			Memory:  getResourceRequest(&pod, corev1.ResourceMemory),
			Storage: getResourceRequest(&pod, corev1.ResourceStorage),
		}
		metrics = append(metrics, metric)
	}

	return metrics, nil
}

// Helper functions

func getPodReadyStatus(pod *corev1.Pod) string {
	readyContainers := 0
	totalContainers := len(pod.Status.ContainerStatuses)

	for _, cs := range pod.Status.ContainerStatuses {
		if cs.Ready {
			readyContainers++
		}
	}

	return fmt.Sprintf("%d/%d", readyContainers, totalContainers)
}

func getPodRestartCount(pod *corev1.Pod) int32 {
	var restarts int32
	for _, cs := range pod.Status.ContainerStatuses {
		restarts += cs.RestartCount
	}
	return restarts
}

func getResourceRequest(pod *corev1.Pod, resourceName corev1.ResourceName) string {
	total := "0"
	for _, container := range pod.Spec.Containers {
		if req, ok := container.Resources.Requests[resourceName]; ok {
			total = req.String()
			break
		}
	}
	if total == "0" {
		return "N/A"
	}
	return total
}

// GetEvents retrieves events from a namespace since a specific time
func (c *Client) GetEvents(ctx context.Context, namespace string, since time.Time) ([]EventInfo, error) {
	events, err := c.clientset.CoreV1().Events(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to list events: %w", err)
	}

	var eventInfos []EventInfo
	for _, event := range events.Items {
		// Filter by time
		if event.LastTimestamp.Time.Before(since) {
			continue
		}

		eventInfo := EventInfo{
			Type:           event.Type,
			Reason:         event.Reason,
			Message:        event.Message,
			InvolvedObject: fmt.Sprintf("%s/%s", event.InvolvedObject.Kind, event.InvolvedObject.Name),
			Timestamp:      event.LastTimestamp.Time,
		}
		eventInfos = append(eventInfos, eventInfo)
	}

	return eventInfos, nil
}

// WatchEvents watches events in real-time
func (c *Client) WatchEvents(ctx context.Context, namespace string) (<-chan EventInfo, error) {
	watcher, err := c.clientset.CoreV1().Events(namespace).Watch(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to watch events: %w", err)
	}

	eventChan := make(chan EventInfo)

	go func() {
		defer close(eventChan)
		defer watcher.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case event, ok := <-watcher.ResultChan():
				if !ok {
					return
				}

				if event.Type == watch.Added || event.Type == watch.Modified {
					if k8sEvent, ok := event.Object.(*corev1.Event); ok {
						eventInfo := EventInfo{
							Type:           k8sEvent.Type,
							Reason:         k8sEvent.Reason,
							Message:        k8sEvent.Message,
							InvolvedObject: fmt.Sprintf("%s/%s", k8sEvent.InvolvedObject.Kind, k8sEvent.InvolvedObject.Name),
							Timestamp:      k8sEvent.LastTimestamp.Time,
						}
						eventChan <- eventInfo
					}
				}
			}
		}
	}()

	return eventChan, nil
}

// ListHPAs lists all HPAs in a namespace
func (c *Client) ListHPAs(ctx context.Context, namespace string) ([]HPAInfo, error) {
	hpas, err := c.clientset.AutoscalingV2().HorizontalPodAutoscalers(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to list HPAs: %w", err)
	}

	var hpaInfos []HPAInfo
	for _, hpa := range hpas.Items {
		minReplicas := int32(1)
		if hpa.Spec.MinReplicas != nil {
			minReplicas = *hpa.Spec.MinReplicas
		}

		targetCPU := "N/A"
		for _, metric := range hpa.Spec.Metrics {
			if metric.Type == autoscalingv2.ResourceMetricSourceType &&
				metric.Resource.Name == corev1.ResourceCPU {
				if metric.Resource.Target.AverageUtilization != nil {
					targetCPU = fmt.Sprintf("%d%%", *metric.Resource.Target.AverageUtilization)
				}
				break
			}
		}

		status := "Active"
		if hpa.Status.CurrentReplicas == 0 {
			status = "Inactive"
		}

		hpaInfo := HPAInfo{
			Name:            hpa.Name,
			Namespace:       hpa.Namespace,
			TargetRef:       hpa.Spec.ScaleTargetRef.Name,
			MinReplicas:     minReplicas,
			MaxReplicas:     hpa.Spec.MaxReplicas,
			CurrentReplicas: hpa.Status.CurrentReplicas,
			TargetCPU:       targetCPU,
			Status:          status,
		}
		hpaInfos = append(hpaInfos, hpaInfo)
	}

	return hpaInfos, nil
}

// CreateHPA creates a new HPA for a deployment
func (c *Client) CreateHPA(ctx context.Context, namespace, deploymentName string, minReplicas, maxReplicas, cpuPercent int32) (string, error) {
	hpaName := deploymentName + "-hpa"

	hpa := &autoscalingv2.HorizontalPodAutoscaler{
		ObjectMeta: metav1.ObjectMeta{
			Name:      hpaName,
			Namespace: namespace,
		},
		Spec: autoscalingv2.HorizontalPodAutoscalerSpec{
			ScaleTargetRef: autoscalingv2.CrossVersionObjectReference{
				APIVersion: "apps/v1",
				Kind:       "Deployment",
				Name:       deploymentName,
			},
			MinReplicas: &minReplicas,
			MaxReplicas: maxReplicas,
			Metrics: []autoscalingv2.MetricSpec{
				{
					Type: autoscalingv2.ResourceMetricSourceType,
					Resource: &autoscalingv2.ResourceMetricSource{
						Name: corev1.ResourceCPU,
						Target: autoscalingv2.MetricTarget{
							Type:               autoscalingv2.UtilizationMetricType,
							AverageUtilization: &cpuPercent,
						},
					},
				},
			},
		},
	}

	_, err := c.clientset.AutoscalingV2().HorizontalPodAutoscalers(namespace).Create(ctx, hpa, metav1.CreateOptions{})
	if err != nil {
		return "", fmt.Errorf("failed to create HPA: %w", err)
	}

	return hpaName, nil
}

// DeleteHPA deletes an HPA
func (c *Client) DeleteHPA(ctx context.Context, namespace, hpaName string) error {
	err := c.clientset.AutoscalingV2().HorizontalPodAutoscalers(namespace).Delete(ctx, hpaName, metav1.DeleteOptions{})
	if err != nil {
		return fmt.Errorf("failed to delete HPA: %w", err)
	}
	return nil
}

// GetNodes retrieves all nodes in the cluster
func (c *Client) GetNodes(ctx context.Context) ([]NodeInfo, error) {
	nodes, err := c.clientset.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to list nodes: %w", err)
	}

	var nodeInfos []NodeInfo
	for _, node := range nodes.Items {
		status := "NotReady"
		for _, condition := range node.Status.Conditions {
			if condition.Type == corev1.NodeReady && condition.Status == corev1.ConditionTrue {
				status = "Ready"
				break
			}
		}

		cpu := node.Status.Capacity[corev1.ResourceCPU]
		memory := node.Status.Capacity[corev1.ResourceMemory]

		nodeInfo := NodeInfo{
			Name:   node.Name,
			Status: status,
			CPU:    cpu.String(),
			Memory: memory.String(),
			Age:    time.Since(node.CreationTimestamp.Time),
		}
		nodeInfos = append(nodeInfos, nodeInfo)
	}

	return nodeInfos, nil
}

// CheckAPIServer checks if the API server is reachable
func (c *Client) CheckAPIServer(ctx context.Context) error {
	_, err := c.clientset.Discovery().ServerVersion()
	return err
}

// ListContexts lists all available contexts
func (c *Client) ListContexts() ([]ContextInfo, string, error) {
	config, err := clientcmd.LoadFromFile(c.kubeconfig)
	if err != nil {
		return nil, "", fmt.Errorf("failed to load kubeconfig: %w", err)
	}

	var contexts []ContextInfo
	for name, context := range config.Contexts {
		contexts = append(contexts, ContextInfo{
			Name:    name,
			Cluster: context.Cluster,
			User:    context.AuthInfo,
		})
	}

	return contexts, config.CurrentContext, nil
}

// SwitchContext switches to a different context
func (c *Client) SwitchContext(contextName string) error {
	config, err := clientcmd.LoadFromFile(c.kubeconfig)
	if err != nil {
		return fmt.Errorf("failed to load kubeconfig: %w", err)
	}

	// Check if context exists
	if _, ok := config.Contexts[contextName]; !ok {
		return fmt.Errorf("context '%s' not found", contextName)
	}

	config.CurrentContext = contextName

	// Write back to file
	err = clientcmd.WriteToFile(*config, c.kubeconfig)
	if err != nil {
		return fmt.Errorf("failed to write kubeconfig: %w", err)
	}

	return nil
}
