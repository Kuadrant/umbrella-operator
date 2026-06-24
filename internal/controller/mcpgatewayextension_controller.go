package controller

import (
	"context"
	"fmt"

	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"

	mcpv1alpha1 "github.com/kuadrant/umbrella-operator/api/v1alpha1"
)

// MCPGatewayExtensionReconciler reconciles MCPGatewayExtension objects
// by rendering the mcp-gateway Helm chart and applying the manifests
type MCPGatewayExtensionReconciler struct {
	client.Client
	Scheme    *runtime.Scheme
	ChartPath string
}

// +kubebuilder:rbac:groups=mcp.kuadrant.io,resources=mcpgatewayextensions,verbs=get;list;watch
// +kubebuilder:rbac:groups=mcp.kuadrant.io,resources=mcpgatewayextensions/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=mcp.kuadrant.io,resources=mcpgatewayextensions/finalizers,verbs=update
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=services;serviceaccounts;secrets,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=networking.istio.io,resources=envoyfilters,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=gateway.networking.k8s.io,resources=httproutes,verbs=get;list;watch;create;update;patch;delete

func (r *MCPGatewayExtensionReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	// Fetch the MCPGatewayExtension
	ext := &mcpv1alpha1.MCPGatewayExtension{}
	if err := r.Get(ctx, req.NamespacedName, ext); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	logger.Info("reconciling MCPGatewayExtension", "name", ext.Name, "namespace", ext.Namespace)

	if r.needsMigration(ctx, ext) {
		if err := r.migrate(ctx, ext); err != nil {
			logger.Error(err, "migration failed")
			return ctrl.Result{}, err
		}
	}

	// Build Helm values from CR spec
	vals := buildValues(ext)

	// Render the chart
	manifest, err := renderChart(r.ChartPath, "mcp-gateway", ext.Namespace, vals)
	if err != nil {
		logger.Error(err, "failed to render chart")
		return ctrl.Result{}, err
	}

	// Split and apply each manifest
	docs := splitManifests(manifest)
	for i, doc := range docs {
		obj, err := parseManifest(doc)
		if err != nil {
			logger.Error(err, "failed to parse manifest", "index", i)
			continue
		}
		if obj == nil {
			continue
		}

		logger.Info("applying resource", "kind", obj.GetKind(), "name", obj.GetName(), "namespace", obj.GetNamespace())
		if err := applyManifest(ctx, r.Client, obj); err != nil {
			logger.Error(err, "failed to apply manifest", "kind", obj.GetKind(), "name", obj.GetName())
			return ctrl.Result{}, fmt.Errorf("failed to apply %s/%s: %w", obj.GetKind(), obj.GetName(), err)
		}
	}

	logger.Info("successfully reconciled MCPGatewayExtension", "name", ext.Name)
	return ctrl.Result{}, nil
}

func buildValues(ext *mcpv1alpha1.MCPGatewayExtension) map[string]interface{} {
	vals := map[string]interface{}{
		"targetRef": map[string]interface{}{
			"group":       ext.Spec.TargetRef.Group,
			"kind":        ext.Spec.TargetRef.Kind,
			"name":        ext.Spec.TargetRef.Name,
			"namespace":   ext.Spec.TargetRef.Namespace,
			"sectionName": ext.Spec.TargetRef.SectionName,
		},
		"publicHost":          ext.Spec.PublicHost,
		"privateHost":         ext.Spec.PrivateHost,
		"httpRouteManagement": string(ext.Spec.HTTPRouteManagement),
		"urlElicitation":      string(ext.Spec.URLElicitation),
		"controller": map[string]interface{}{
			"enabled": true,
		},
		"broker": map[string]interface{}{
			"replicas": 1,
			"logLevel": "",
		},
	}

	if ext.Spec.BackendPingIntervalSeconds != nil {
		vals["backendPingIntervalSeconds"] = *ext.Spec.BackendPingIntervalSeconds
	} else {
		vals["backendPingIntervalSeconds"] = 60
	}

	// Trusted headers key
	if ext.Spec.TrustedHeadersKey != nil {
		vals["trustedHeadersKey"] = map[string]interface{}{
			"enabled":    true,
			"secretName": ext.Spec.TrustedHeadersKey.SecretName,
		}
	} else {
		vals["trustedHeadersKey"] = map[string]interface{}{
			"enabled":    false,
			"secretName": "",
		}
	}

	// Session store
	if ext.Spec.SessionStore != nil {
		vals["sessionStore"] = map[string]interface{}{
			"enabled":    true,
			"secretName": ext.Spec.SessionStore.SecretName,
		}
	} else {
		vals["sessionStore"] = map[string]interface{}{
			"enabled":    false,
			"secretName": "",
		}
	}

	// OAuth protected resource
	if ext.Spec.OAuthProtectedResource != nil {
		opr := ext.Spec.OAuthProtectedResource
		vals["oauthProtectedResource"] = map[string]interface{}{
			"enabled":                true,
			"authorizationServers":   opr.AuthorizationServers,
			"resourceName":           opr.ResourceName,
			"resource":               opr.Resource,
			"bearerMethodsSupported": opr.BearerMethodsSupported,
			"scopesSupported":        opr.ScopesSupported,
		}
	} else {
		vals["oauthProtectedResource"] = map[string]interface{}{
			"enabled":              false,
			"authorizationServers": []string{},
		}
	}

	return vals
}

// SetupWithManager sets up the controller with the Manager
func (r *MCPGatewayExtensionReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&mcpv1alpha1.MCPGatewayExtension{}).
		Named("mcpgatewayextension").
		Complete(r)
}
