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

// DeploymentInfo contains deployment information
type DeploymentInfo struct {
	Name              string
	Namespace         string
	Replicas          int32
	ReadyReplicas     int32
	UpdatedReplicas   int32
	AvailableReplicas int32
	CreationTime      time.Time
}

// DeploymentStatus contains detailed deployment status
type DeploymentStatus struct {
	Name              string
	Replicas          int32
	ReadyReplicas     int32
	UpdatedReplicas   int32
	AvailableReplicas int32
	Conditions        []DeploymentCondition
	Strategy          string
	MaxUnavailable    string
	MaxSurge          string
}

// DeploymentCondition contains deployment condition
type DeploymentCondition struct {
	Type    string
	Status  string
	Reason  string
	Message string
}

// RevisionInfo contains revision history information
type RevisionInfo struct {
	Revision     int64
	ChangeCause  string
	CreationTime time.Time
}

// ServiceInfo contains service information
type ServiceInfo struct {
	Name         string
	Namespace    string
	Type         string
	ClusterIP    string
	ExternalIP   string
	Ports        string
	CreationTime time.Time
}

// ServiceDetail contains detailed service information
type ServiceDetail struct {
	Name       string
	Namespace  string
	Type       string
	ClusterIP  string
	ExternalIP string
	Ports      []ServicePort
	Selector   map[string]string
	Endpoints  string
}

// ServicePort contains service port information
type ServicePort struct {
	Name     string
	Port     int32
	NodePort int32
	Protocol string
}

// ConfigMapInfo contains configmap information
type ConfigMapInfo struct {
	Name         string
	Namespace    string
	DataCount    int
	CreationTime time.Time
}

// ConfigMapDetail contains detailed configmap information
type ConfigMapDetail struct {
	Name      string
	Namespace string
	Data      map[string]string
}

// SecretInfo contains secret information
type SecretInfo struct {
	Name         string
	Namespace    string
	Type         string
	DataCount    int
	CreationTime time.Time
}

// SecretDetail contains detailed secret information
type SecretDetail struct {
	Name      string
	Namespace string
	Type      string
	Data      map[string]string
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

// ListDeployments lists all deployments in a namespace
func (c *Client) ListDeployments(ctx context.Context, namespace string) ([]DeploymentInfo, error) {
	deployments, err := c.clientset.AppsV1().Deployments(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to list deployments: %w", err)
	}

	var deployInfos []DeploymentInfo
	for _, deploy := range deployments.Items {
		replicas := int32(0)
		if deploy.Spec.Replicas != nil {
			replicas = *deploy.Spec.Replicas
		}

		deployInfo := DeploymentInfo{
			Name:              deploy.Name,
			Namespace:         deploy.Namespace,
			Replicas:          replicas,
			ReadyReplicas:     deploy.Status.ReadyReplicas,
			UpdatedReplicas:   deploy.Status.UpdatedReplicas,
			AvailableReplicas: deploy.Status.AvailableReplicas,
			CreationTime:      deploy.CreationTimestamp.Time,
		}
		deployInfos = append(deployInfos, deployInfo)
	}

	return deployInfos, nil
}

// GetDeploymentStatus gets detailed status of a deployment
func (c *Client) GetDeploymentStatus(ctx context.Context, namespace, name string) (*DeploymentStatus, error) {
	deploy, err := c.clientset.AppsV1().Deployments(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get deployment: %w", err)
	}

	replicas := int32(0)
	if deploy.Spec.Replicas != nil {
		replicas = *deploy.Spec.Replicas
	}

	var conditions []DeploymentCondition
	for _, cond := range deploy.Status.Conditions {
		conditions = append(conditions, DeploymentCondition{
			Type:    string(cond.Type),
			Status:  string(cond.Status),
			Reason:  cond.Reason,
			Message: cond.Message,
		})
	}

	strategy := string(deploy.Spec.Strategy.Type)
	maxUnavailable := "N/A"
	maxSurge := "N/A"

	if deploy.Spec.Strategy.RollingUpdate != nil {
		if deploy.Spec.Strategy.RollingUpdate.MaxUnavailable != nil {
			maxUnavailable = deploy.Spec.Strategy.RollingUpdate.MaxUnavailable.String()
		}
		if deploy.Spec.Strategy.RollingUpdate.MaxSurge != nil {
			maxSurge = deploy.Spec.Strategy.RollingUpdate.MaxSurge.String()
		}
	}

	status := &DeploymentStatus{
		Name:              deploy.Name,
		Replicas:          replicas,
		ReadyReplicas:     deploy.Status.ReadyReplicas,
		UpdatedReplicas:   deploy.Status.UpdatedReplicas,
		AvailableReplicas: deploy.Status.AvailableReplicas,
		Conditions:        conditions,
		Strategy:          strategy,
		MaxUnavailable:    maxUnavailable,
		MaxSurge:          maxSurge,
	}

	return status, nil
}

// GetDeploymentHistory gets rollout history of a deployment
func (c *Client) GetDeploymentHistory(ctx context.Context, namespace, name string) ([]RevisionInfo, error) {
	// Get ReplicaSets owned by this deployment
	rsList, err := c.clientset.AppsV1().ReplicaSets(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to list replicasets: %w", err)
	}

	// Get deployment to find owner UID
	deploy, err := c.clientset.AppsV1().Deployments(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get deployment: %w", err)
	}

	var revisions []RevisionInfo
	for _, rs := range rsList.Items {
		// Check if ReplicaSet is owned by this deployment
		isOwned := false
		for _, owner := range rs.OwnerReferences {
			if owner.UID == deploy.UID {
				isOwned = true
				break
			}
		}

		if !isOwned {
			continue
		}

		// Get revision number from annotation
		revisionStr, ok := rs.Annotations["deployment.kubernetes.io/revision"]
		if !ok {
			continue
		}

		var revision int64
		fmt.Sscanf(revisionStr, "%d", &revision)

		changeCause := rs.Annotations["kubernetes.io/change-cause"]

		revisions = append(revisions, RevisionInfo{
			Revision:     revision,
			ChangeCause:  changeCause,
			CreationTime: rs.CreationTimestamp.Time,
		})
	}

	// Sort by revision number
	for i := 0; i < len(revisions); i++ {
		for j := i + 1; j < len(revisions); j++ {
			if revisions[i].Revision > revisions[j].Revision {
				revisions[i], revisions[j] = revisions[j], revisions[i]
			}
		}
	}

	return revisions, nil
}

// RestartDeployment restarts a deployment by adding a restart annotation
func (c *Client) RestartDeployment(ctx context.Context, namespace, name string) error {
	deploy, err := c.clientset.AppsV1().Deployments(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return fmt.Errorf("failed to get deployment: %w", err)
	}

	if deploy.Spec.Template.Annotations == nil {
		deploy.Spec.Template.Annotations = make(map[string]string)
	}

	deploy.Spec.Template.Annotations["kubectl.kubernetes.io/restartedAt"] = time.Now().Format(time.RFC3339)

	_, err = c.clientset.AppsV1().Deployments(namespace).Update(ctx, deploy, metav1.UpdateOptions{})
	if err != nil {
		return fmt.Errorf("failed to restart deployment: %w", err)
	}

	return nil
}

// UndoDeployment rolls back to the previous revision
func (c *Client) UndoDeployment(ctx context.Context, namespace, name string) error {
	// Get deployment
	deploy, err := c.clientset.AppsV1().Deployments(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return fmt.Errorf("failed to get deployment: %w", err)
	}

	// Add rollback annotation
	if deploy.Annotations == nil {
		deploy.Annotations = make(map[string]string)
	}
	deploy.Annotations["deployment.kubernetes.io/rollback-to"] = "0" // 0 means previous revision

	_, err = c.clientset.AppsV1().Deployments(namespace).Update(ctx, deploy, metav1.UpdateOptions{})
	if err != nil {
		return fmt.Errorf("failed to undo deployment: %w", err)
	}

	return nil
}

// RollbackDeployment rolls back to a specific revision
func (c *Client) RollbackDeployment(ctx context.Context, namespace, name string, revision int64) error {
	deploy, err := c.clientset.AppsV1().Deployments(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return fmt.Errorf("failed to get deployment: %w", err)
	}

	// Add rollback annotation
	if deploy.Annotations == nil {
		deploy.Annotations = make(map[string]string)
	}
	deploy.Annotations["deployment.kubernetes.io/rollback-to"] = fmt.Sprintf("%d", revision)

	_, err = c.clientset.AppsV1().Deployments(namespace).Update(ctx, deploy, metav1.UpdateOptions{})
	if err != nil {
		return fmt.Errorf("failed to rollback deployment: %w", err)
	}

	return nil
}

// ListServices lists all services in a namespace
func (c *Client) ListServices(ctx context.Context, namespace string) ([]ServiceInfo, error) {
	services, err := c.clientset.CoreV1().Services(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to list services: %w", err)
	}

	var serviceInfos []ServiceInfo
	for _, svc := range services.Items {
		ports := formatServicePorts(svc.Spec.Ports)
		externalIP := ""
		
		if svc.Spec.Type == corev1.ServiceTypeLoadBalancer {
			if len(svc.Status.LoadBalancer.Ingress) > 0 {
				externalIP = svc.Status.LoadBalancer.Ingress[0].IP
				if externalIP == "" {
					externalIP = svc.Status.LoadBalancer.Ingress[0].Hostname
				}
			}
		} else if svc.Spec.Type == corev1.ServiceTypeNodePort {
			externalIP = "<nodes>"
		}

		serviceInfo := ServiceInfo{
			Name:         svc.Name,
			Namespace:    svc.Namespace,
			Type:         string(svc.Spec.Type),
			ClusterIP:    svc.Spec.ClusterIP,
			ExternalIP:   externalIP,
			Ports:        ports,
			CreationTime: svc.CreationTimestamp.Time,
		}
		serviceInfos = append(serviceInfos, serviceInfo)
	}

	return serviceInfos, nil
}

// GetService gets detailed information about a service
func (c *Client) GetService(ctx context.Context, namespace, name string) (*ServiceDetail, error) {
	svc, err := c.clientset.CoreV1().Services(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get service: %w", err)
	}

	var ports []ServicePort
	for _, port := range svc.Spec.Ports {
		ports = append(ports, ServicePort{
			Name:     port.Name,
			Port:     port.Port,
			NodePort: port.NodePort,
			Protocol: string(port.Protocol),
		})
	}

	externalIP := ""
	if svc.Spec.Type == corev1.ServiceTypeLoadBalancer {
		if len(svc.Status.LoadBalancer.Ingress) > 0 {
			externalIP = svc.Status.LoadBalancer.Ingress[0].IP
			if externalIP == "" {
				externalIP = svc.Status.LoadBalancer.Ingress[0].Hostname
			}
		}
	}

	// Get endpoints
	endpoints, _ := c.clientset.CoreV1().Endpoints(namespace).Get(ctx, name, metav1.GetOptions{})
	endpointStr := "<none>"
	if endpoints != nil && len(endpoints.Subsets) > 0 {
		count := 0
		for _, subset := range endpoints.Subsets {
			count += len(subset.Addresses)
		}
		endpointStr = fmt.Sprintf("%d endpoint(s)", count)
	}

	detail := &ServiceDetail{
		Name:       svc.Name,
		Namespace:  svc.Namespace,
		Type:       string(svc.Spec.Type),
		ClusterIP:  svc.Spec.ClusterIP,
		ExternalIP: externalIP,
		Ports:      ports,
		Selector:   svc.Spec.Selector,
		Endpoints:  endpointStr,
	}

	return detail, nil
}

// ListConfigMaps lists all configmaps in a namespace
func (c *Client) ListConfigMaps(ctx context.Context, namespace string) ([]ConfigMapInfo, error) {
	configmaps, err := c.clientset.CoreV1().ConfigMaps(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to list configmaps: %w", err)
	}

	var configMapInfos []ConfigMapInfo
	for _, cm := range configmaps.Items {
		configMapInfo := ConfigMapInfo{
			Name:         cm.Name,
			Namespace:    cm.Namespace,
			DataCount:    len(cm.Data),
			CreationTime: cm.CreationTimestamp.Time,
		}
		configMapInfos = append(configMapInfos, configMapInfo)
	}

	return configMapInfos, nil
}

// GetConfigMap gets detailed information about a configmap
func (c *Client) GetConfigMap(ctx context.Context, namespace, name string) (*ConfigMapDetail, error) {
	cm, err := c.clientset.CoreV1().ConfigMaps(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get configmap: %w", err)
	}

	detail := &ConfigMapDetail{
		Name:      cm.Name,
		Namespace: cm.Namespace,
		Data:      cm.Data,
	}

	return detail, nil
}

// DeleteConfigMap deletes a configmap
func (c *Client) DeleteConfigMap(ctx context.Context, namespace, name string) error {
	err := c.clientset.CoreV1().ConfigMaps(namespace).Delete(ctx, name, metav1.DeleteOptions{})
	if err != nil {
		return fmt.Errorf("failed to delete configmap: %w", err)
	}
	return nil
}

// ListSecrets lists all secrets in a namespace
func (c *Client) ListSecrets(ctx context.Context, namespace string) ([]SecretInfo, error) {
	secrets, err := c.clientset.CoreV1().Secrets(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to list secrets: %w", err)
	}

	var secretInfos []SecretInfo
	for _, secret := range secrets.Items {
		secretInfo := SecretInfo{
			Name:         secret.Name,
			Namespace:    secret.Namespace,
			Type:         string(secret.Type),
			DataCount:    len(secret.Data),
			CreationTime: secret.CreationTimestamp.Time,
		}
		secretInfos = append(secretInfos, secretInfo)
	}

	return secretInfos, nil
}

// GetSecret gets detailed information about a secret
func (c *Client) GetSecret(ctx context.Context, namespace, name string) (*SecretDetail, error) {
	secret, err := c.clientset.CoreV1().Secrets(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get secret: %w", err)
	}

	data := make(map[string]string)
	for key, value := range secret.Data {
		data[key] = string(value)
	}

	detail := &SecretDetail{
		Name:      secret.Name,
		Namespace: secret.Namespace,
		Type:      string(secret.Type),
		Data:      data,
	}

	return detail, nil
}

// DeleteSecret deletes a secret
func (c *Client) DeleteSecret(ctx context.Context, namespace, name string) error {
	err := c.clientset.CoreV1().Secrets(namespace).Delete(ctx, name, metav1.DeleteOptions{})
	if err != nil {
		return fmt.Errorf("failed to delete secret: %w", err)
	}
	return nil
}

// Helper function to format service ports
func formatServicePorts(ports []corev1.ServicePort) string {
	if len(ports) == 0 {
		return "<none>"
	}

	result := ""
	for i, port := range ports {
		if i > 0 {
			result += ","
		}
		if port.NodePort > 0 {
			result += fmt.Sprintf("%d:%d/%s", port.Port, port.NodePort, port.Protocol)
		} else {
			result += fmt.Sprintf("%d/%s", port.Port, port.Protocol)
		}
	}
	return result
}
