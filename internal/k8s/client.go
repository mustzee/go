package k8s

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/util/homedir"
)

// Client wraps the Kubernetes clientset
type Client struct {
	clientset *kubernetes.Clientset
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

	return &Client{clientset: clientset}, nil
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
