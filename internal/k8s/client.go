package k8s

import (
	"context"
	"os"
	"path/filepath"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
)

// Default timeout for K8s API calls
const apiTimeout = 10 * time.Second

type Client struct {
	cs *kubernetes.Clientset
}

func New() (*Client, error) {
	kubeconfig := os.Getenv("KUBECONFIG")
	if kubeconfig == "" {
		home, _ := os.UserHomeDir()
		kubeconfig = filepath.Join(home, ".kube", "config")
	}

	config, err := clientcmd.BuildConfigFromFlags("", kubeconfig)
	if err != nil {
		return nil, err
	}

	// Set timeouts on the client
	config.Timeout = apiTimeout

	cs, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, err
	}

	return &Client{cs: cs}, nil
}

func (c *Client) GetTraefikIP(ctx context.Context) string {
	ip, _ := c.GetTraefikInfo(ctx)
	return ip
}

func (c *Client) GetTraefikInfo(ctx context.Context) (ip string, port int32) {
	ip = "127.0.0.1"
	port = 80

	ctx, cancel := context.WithTimeout(ctx, apiTimeout)
	defer cancel()

	svc, err := c.cs.CoreV1().Services("kube-system").Get(ctx, "traefik", metav1.GetOptions{})
	if err != nil {
		return
	}

	for _, p := range svc.Spec.Ports {
		if p.Name == "web" || p.Port == 80 || p.Port == 443 {
			port = p.Port
			break
		}
	}
	if len(svc.Spec.Ports) > 0 && port == 80 {
		port = svc.Spec.Ports[0].Port
	}

	if len(svc.Status.LoadBalancer.Ingress) > 0 && svc.Status.LoadBalancer.Ingress[0].IP != "" {
		ip = svc.Status.LoadBalancer.Ingress[0].IP
	}

	return
}

func (c *Client) HasTraefik(ctx context.Context) bool {
	ctx, cancel := context.WithTimeout(ctx, apiTimeout)
	defer cancel()
	_, err := c.cs.CoreV1().Services("kube-system").Get(ctx, "traefik", metav1.GetOptions{})
	return err == nil
}
