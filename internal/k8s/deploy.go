package k8s

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"

	"deployer/internal/hosts"
)

// Constants
const (
	Namespace       = "default"
	MinNodePort     = 30000
	MaxNodePort     = 32767
	DefaultPort     = 80
	DefaultNodePort = 30080
	DefaultReplicas = 1
)

// Reserved names that could conflict with system services
var reservedNames = []string{"traefik", "kubernetes", "kube-dns", "coredns"}

// Valid name pattern (DNS-1123 subdomain)
var validNameRegex = regexp.MustCompile(`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`)

type App struct {
	Name     string
	Image    string
	Port     int32
	NodePort int32
	Host     string
	Replicas int32
}

func (c *Client) Deploy(ctx context.Context, app App) error {
	ctx, cancel := context.WithTimeout(ctx, apiTimeout)
	defer cancel()

	if app.Replicas == 0 {
		app.Replicas = DefaultReplicas
	}

	if err := c.validateDeploy(ctx, app); err != nil {
		return err
	}

	// Deployment
	dep := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Name: app.Name, Namespace: Namespace},
		Spec: appsv1.DeploymentSpec{
			Replicas: &app.Replicas,
			Selector: &metav1.LabelSelector{MatchLabels: map[string]string{"app": app.Name}},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{"app": app.Name}},
				Spec: corev1.PodSpec{
					Containers: []corev1.Container{{
						Name:  app.Name,
						Image: app.Image,
						Ports: []corev1.ContainerPort{{ContainerPort: app.Port}},
					}},
				},
			},
		},
	}
	if _, err := c.cs.AppsV1().Deployments(Namespace).Create(ctx, dep, metav1.CreateOptions{}); err != nil {
		return fmt.Errorf("deployment: %w", err)
	}

	// Service
	svc := &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{Name: app.Name + "-svc", Namespace: Namespace},
		Spec: corev1.ServiceSpec{
			Selector: map[string]string{"app": app.Name},
			Type:     corev1.ServiceTypeNodePort,
			Ports: []corev1.ServicePort{{
				Port:       app.Port,
				TargetPort: intstr.FromInt32(app.Port),
				NodePort:   app.NodePort,
			}},
		},
	}
	if _, err := c.cs.CoreV1().Services(Namespace).Create(ctx, svc, metav1.CreateOptions{}); err != nil {
		c.cs.AppsV1().Deployments(Namespace).Delete(ctx, app.Name, metav1.DeleteOptions{})
		return fmt.Errorf("service: %w", err)
	}

	// Ingress
	if app.Host != "" {
		pathType := networkingv1.PathTypePrefix
		ing := &networkingv1.Ingress{
			ObjectMeta: metav1.ObjectMeta{Name: app.Name + "-ingress", Namespace: Namespace},
			Spec: networkingv1.IngressSpec{
				Rules: []networkingv1.IngressRule{{
					Host: app.Host,
					IngressRuleValue: networkingv1.IngressRuleValue{
						HTTP: &networkingv1.HTTPIngressRuleValue{
							Paths: []networkingv1.HTTPIngressPath{{
								Path:     "/",
								PathType: &pathType,
								Backend: networkingv1.IngressBackend{
									Service: &networkingv1.IngressServiceBackend{
										Name: app.Name + "-svc",
										Port: networkingv1.ServiceBackendPort{Number: app.Port},
									},
								},
							}},
						},
					},
				}},
			},
		}
		if _, err := c.cs.NetworkingV1().Ingresses(Namespace).Create(ctx, ing, metav1.CreateOptions{}); err != nil {
			c.cs.CoreV1().Services(Namespace).Delete(ctx, app.Name+"-svc", metav1.DeleteOptions{})
			c.cs.AppsV1().Deployments(Namespace).Delete(ctx, app.Name, metav1.DeleteOptions{})
			return fmt.Errorf("ingress: %w", err)
		}

		ip := c.GetTraefikIP(ctx)
		if err := hosts.Add(ip, app.Host); err != nil {
			return fmt.Errorf("deployed but hosts file failed (run as admin): %w", err)
		}
	}

	return nil
}

func (c *Client) validateDeploy(ctx context.Context, app App) error {
	// Validate name format (DNS-1123)
	if !validNameRegex.MatchString(app.Name) {
		return fmt.Errorf("invalid name '%s': must be lowercase, alphanumeric, and may contain hyphens", app.Name)
	}

	if len(app.Name) > 63 {
		return fmt.Errorf("name too long: max 63 characters")
	}

	// Check reserved names
	nameLower := strings.ToLower(app.Name)
	for _, reserved := range reservedNames {
		if nameLower == reserved {
			return fmt.Errorf("'%s' is a reserved name", app.Name)
		}
	}

	// Check if name already exists
	if _, err := c.cs.AppsV1().Deployments(Namespace).Get(ctx, app.Name, metav1.GetOptions{}); err == nil {
		return fmt.Errorf("name '%s' already exists", app.Name)
	}

	// Validate NodePort range
	if app.NodePort > 0 && (app.NodePort < MinNodePort || app.NodePort > MaxNodePort) {
		return fmt.Errorf("NodePort must be %d-%d, got %d", MinNodePort, MaxNodePort, app.NodePort)
	}

	// Check NodePort conflicts across all namespaces
	if app.NodePort > 0 {
		namespaces, _ := c.cs.CoreV1().Namespaces().List(ctx, metav1.ListOptions{})
		if namespaces != nil {
			for _, ns := range namespaces.Items {
				svcs, err := c.cs.CoreV1().Services(ns.Name).List(ctx, metav1.ListOptions{})
				if err == nil {
					for _, svc := range svcs.Items {
						for _, port := range svc.Spec.Ports {
							if port.NodePort == app.NodePort {
								return fmt.Errorf("NodePort %d already used by '%s/%s'", app.NodePort, ns.Name, svc.Name)
							}
						}
					}
				}
			}
		}
	}

	// Check Host and Traefik
	if app.Host != "" {
		if !c.HasTraefik(ctx) {
			return fmt.Errorf("Traefik not found - ingress won't work")
		}

		ings, err := c.cs.NetworkingV1().Ingresses(Namespace).List(ctx, metav1.ListOptions{})
		if err == nil {
			for _, ing := range ings.Items {
				for _, rule := range ing.Spec.Rules {
					if rule.Host == app.Host {
						return fmt.Errorf("Host '%s' already used by '%s'", app.Host, ing.Name)
					}
				}
			}
		}
	}

	return nil
}

type AppInfo struct {
	Name     string
	Image    string
	Replicas string
	Status   string
	NodePort string
	Host     string
	URL      string
}

func (c *Client) List(ctx context.Context) ([]AppInfo, error) {
	ctx, cancel := context.WithTimeout(ctx, apiTimeout)
	defer cancel()

	deps, err := c.cs.AppsV1().Deployments(Namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	_, traefikPort := c.GetTraefikInfo(ctx)

	var apps []AppInfo
	for _, d := range deps.Items {
		img := ""
		if len(d.Spec.Template.Spec.Containers) > 0 {
			img = d.Spec.Template.Spec.Containers[0].Image
		}

		desired := int32(1)
		if d.Spec.Replicas != nil {
			desired = *d.Spec.Replicas
		}

		status := "Pending"
		if d.Status.ReadyReplicas == desired && desired > 0 {
			status = "Running"
		}

		np := "-"
		if svc, err := c.cs.CoreV1().Services(Namespace).Get(ctx, d.Name+"-svc", metav1.GetOptions{}); err == nil {
			if len(svc.Spec.Ports) > 0 && svc.Spec.Ports[0].NodePort > 0 {
				np = fmt.Sprintf("localhost:%d", svc.Spec.Ports[0].NodePort)
			}
		}

		host := "-"
		url := ""
		if ing, err := c.cs.NetworkingV1().Ingresses(Namespace).Get(ctx, d.Name+"-ingress", metav1.GetOptions{}); err == nil {
			if len(ing.Spec.Rules) > 0 {
				host = ing.Spec.Rules[0].Host
				if traefikPort == 80 {
					url = fmt.Sprintf("http://%s", host)
				} else {
					url = fmt.Sprintf("http://%s:%d", host, traefikPort)
				}
			}
		}

		apps = append(apps, AppInfo{
			Name:     d.Name,
			Image:    img,
			Replicas: fmt.Sprintf("%d/%d", d.Status.ReadyReplicas, desired),
			Status:   status,
			NodePort: np,
			Host:     host,
			URL:      url,
		})
	}
	return apps, nil
}

func (c *Client) Delete(ctx context.Context, name string) error {
	ctx, cancel := context.WithTimeout(ctx, apiTimeout)
	defer cancel()

	var errs []string

	// Get host before deleting to remove from hosts file
	if ing, err := c.cs.NetworkingV1().Ingresses(Namespace).Get(ctx, name+"-ingress", metav1.GetOptions{}); err == nil {
		if len(ing.Spec.Rules) > 0 {
			hosts.Remove(ing.Spec.Rules[0].Host)
		}
		if err := c.cs.NetworkingV1().Ingresses(Namespace).Delete(ctx, name+"-ingress", metav1.DeleteOptions{}); err != nil && !errors.IsNotFound(err) {
			errs = append(errs, fmt.Sprintf("ingress: %v", err))
		}
	}

	if err := c.cs.CoreV1().Services(Namespace).Delete(ctx, name+"-svc", metav1.DeleteOptions{}); err != nil && !errors.IsNotFound(err) {
		errs = append(errs, fmt.Sprintf("service: %v", err))
	}

	if err := c.cs.AppsV1().Deployments(Namespace).Delete(ctx, name, metav1.DeleteOptions{}); err != nil && !errors.IsNotFound(err) {
		errs = append(errs, fmt.Sprintf("deployment: %v", err))
	}

	if len(errs) > 0 {
		return fmt.Errorf("%s", strings.Join(errs, "; "))
	}
	return nil
}
