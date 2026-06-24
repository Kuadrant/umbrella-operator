package controller

import (
	"context"
	"fmt"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/log"
	gatewayv1 "sigs.k8s.io/gateway-api/apis/v1"

	mcpv1alpha1 "github.com/kuadrant/umbrella-operator/api/v1alpha1"
)

const (
	brokerDeploymentName     = "mcp-gateway"
	controllerDeploymentName = "mcp-gateway-controller"
)

func (r *MCPGatewayExtensionReconciler) needsMigration(ctx context.Context, ext *mcpv1alpha1.MCPGatewayExtension) bool {
	logger := log.FromContext(ctx)

	dep := &appsv1.Deployment{}
	err := r.Get(ctx, types.NamespacedName{Name: brokerDeploymentName, Namespace: ext.Namespace}, dep)
	if err != nil {
		return false
	}

	if hasOwnerRefTo(dep.OwnerReferences, ext.UID) {
		logger.Info("migration needed: broker-router has ownerReference to MCPGatewayExtension",
			"deployment", brokerDeploymentName, "extensionUID", ext.UID)
		return true
	}

	return false
}

func (r *MCPGatewayExtensionReconciler) migrate(ctx context.Context, ext *mcpv1alpha1.MCPGatewayExtension) error {
	logger := log.FromContext(ctx)
	logger.Info("starting migration from mcp-controller", "extension", ext.Name)

	if err := r.scaleDownController(ctx, ext.Namespace); err != nil {
		return fmt.Errorf("failed to scale down controller: %w", err)
	}

	if err := r.stripOwnerReferences(ctx, ext); err != nil {
		return fmt.Errorf("failed to strip owner references: %w", err)
	}

	logger.Info("migration complete", "extension", ext.Name)
	return nil
}

func (r *MCPGatewayExtensionReconciler) scaleDownController(ctx context.Context, namespace string) error {
	logger := log.FromContext(ctx)

	dep := &appsv1.Deployment{}
	err := r.Get(ctx, types.NamespacedName{Name: controllerDeploymentName, Namespace: namespace}, dep)
	if err != nil {
		if apierrors.IsNotFound(err) {
			return nil
		}
		return err
	}

	if dep.Spec.Replicas != nil && *dep.Spec.Replicas == 0 {
		logger.Info("controller already scaled to 0")
		return nil
	}

	logger.Info("scaling down mcp-controller to 0", "deployment", controllerDeploymentName)
	dep.Spec.Replicas = ptr.To(int32(0))
	return r.Update(ctx, dep)
}

func (r *MCPGatewayExtensionReconciler) stripOwnerReferences(ctx context.Context, ext *mcpv1alpha1.MCPGatewayExtension) error {
	logger := log.FromContext(ctx)
	ns := ext.Namespace

	// Deployments
	if err := r.stripOwnerRefFromDeployment(ctx, brokerDeploymentName, ns, ext.UID); err != nil {
		return err
	}

	// Services
	if err := r.stripOwnerRefFromService(ctx, brokerDeploymentName, ns, ext.UID); err != nil {
		return err
	}

	// ServiceAccounts
	if err := r.stripOwnerRefFromServiceAccount(ctx, brokerDeploymentName, ns, ext.UID); err != nil {
		return err
	}

	// HTTPRoutes
	for _, name := range []string{"mcp-gateway-route", "mcp-gateway-tokens-route"} {
		if err := r.stripOwnerRefFromHTTPRoute(ctx, name, ns, ext.UID); err != nil {
			return err
		}
	}

	// Secrets
	for _, name := range []string{"mcp-gateway-session-signing-key", "mcp-gateway-config"} {
		if err := r.stripOwnerRefFromSecret(ctx, name, ns, ext.UID); err != nil {
			return err
		}
	}

	logger.Info("stripped ownerReferences from all managed resources")
	return nil
}

func (r *MCPGatewayExtensionReconciler) stripOwnerRefFromDeployment(ctx context.Context, name, namespace string, ownerUID types.UID) error {
	obj := &appsv1.Deployment{}
	if err := r.Get(ctx, types.NamespacedName{Name: name, Namespace: namespace}, obj); err != nil {
		if apierrors.IsNotFound(err) {
			return nil
		}
		return err
	}
	cleaned := removeOwnerRef(obj.OwnerReferences, ownerUID)
	if len(cleaned) == len(obj.OwnerReferences) {
		return nil
	}
	obj.OwnerReferences = cleaned
	return r.Update(ctx, obj)
}

func (r *MCPGatewayExtensionReconciler) stripOwnerRefFromService(ctx context.Context, name, namespace string, ownerUID types.UID) error {
	obj := &corev1.Service{}
	if err := r.Get(ctx, types.NamespacedName{Name: name, Namespace: namespace}, obj); err != nil {
		if apierrors.IsNotFound(err) {
			return nil
		}
		return err
	}
	cleaned := removeOwnerRef(obj.OwnerReferences, ownerUID)
	if len(cleaned) == len(obj.OwnerReferences) {
		return nil
	}
	obj.OwnerReferences = cleaned
	return r.Update(ctx, obj)
}

func (r *MCPGatewayExtensionReconciler) stripOwnerRefFromServiceAccount(ctx context.Context, name, namespace string, ownerUID types.UID) error {
	obj := &corev1.ServiceAccount{}
	if err := r.Get(ctx, types.NamespacedName{Name: name, Namespace: namespace}, obj); err != nil {
		if apierrors.IsNotFound(err) {
			return nil
		}
		return err
	}
	cleaned := removeOwnerRef(obj.OwnerReferences, ownerUID)
	if len(cleaned) == len(obj.OwnerReferences) {
		return nil
	}
	obj.OwnerReferences = cleaned
	return r.Update(ctx, obj)
}

func (r *MCPGatewayExtensionReconciler) stripOwnerRefFromHTTPRoute(ctx context.Context, name, namespace string, ownerUID types.UID) error {
	obj := &gatewayv1.HTTPRoute{}
	if err := r.Get(ctx, types.NamespacedName{Name: name, Namespace: namespace}, obj); err != nil {
		if apierrors.IsNotFound(err) {
			return nil
		}
		return err
	}
	cleaned := removeOwnerRef(obj.OwnerReferences, ownerUID)
	if len(cleaned) == len(obj.OwnerReferences) {
		return nil
	}
	obj.OwnerReferences = cleaned
	return r.Update(ctx, obj)
}

func (r *MCPGatewayExtensionReconciler) stripOwnerRefFromSecret(ctx context.Context, name, namespace string, ownerUID types.UID) error {
	obj := &corev1.Secret{}
	if err := r.Get(ctx, types.NamespacedName{Name: name, Namespace: namespace}, obj); err != nil {
		if apierrors.IsNotFound(err) {
			return nil
		}
		return err
	}
	cleaned := removeOwnerRef(obj.OwnerReferences, ownerUID)
	if len(cleaned) == len(obj.OwnerReferences) {
		return nil
	}
	obj.OwnerReferences = cleaned
	return r.Update(ctx, obj)
}

func hasOwnerRefTo(refs []metav1.OwnerReference, uid types.UID) bool {
	for _, ref := range refs {
		if ref.UID == uid {
			return true
		}
	}
	return false
}

func removeOwnerRef(refs []metav1.OwnerReference, uid types.UID) []metav1.OwnerReference {
	var result []metav1.OwnerReference
	for _, ref := range refs {
		if ref.UID != uid {
			result = append(result, ref)
		}
	}
	return result
}
