package main

// ClusterAuth must never inherit a non-default spec.managementPolicies.
//
// Its controller in provider-upjet-aws is hand-written rather than generated, and it never passes
// managed.WithManagementPolicies(), so a non-default value is rejected with "the feature is not enabled" and the
// resource never syncs. Nothing downstream can then read the {id}-ekscluster kubeconfig secret.
//
// The second assertion is the other half of the proof: a normal composed resource must still receive the caller's
// policy, so the pin is scoped to ClusterAuth alone and propagation is untouched.

import (
	"k8s.io/utils/ptr"

	metav1alpha1 "dev.upbound.io/models/io/upbound/dev/meta/v1alpha1"
	eksv1beta1 "dev.upbound.io/models/io/upbound/m/aws/eks/v1beta1"
)

func managementPolicyTests() []metav1alpha1.CompositionTest {
	// The value the control plane configuration sends for managementMode: Provision, i.e. the first real consumer of
	// the non-default path.
	nonDefault := []string{"Observe", "Create", "Update", "LateInitialize"}
	x := xr(managementPolicies(nonDefault...))

	// ClusterAuth is only composed once the Cluster reports Ready, so feed a ready Cluster in rather than relying on a
	// first-pass render.
	readyCluster := observed(
		eksv1beta1.Cluster{
			APIVersion: ptr.To(eksv1beta1.ClusterAPIVersioneksAwsMUpboundIoV1Beta1),
			Kind:       ptr.To(eksv1beta1.ClusterKindCluster),
			Metadata:   annotated("kubernetesCluster", nil),
			Spec: &eksv1beta1.ClusterSpec{
				ForProvider:        &eksv1beta1.ClusterSpecForProvider{Region: ptr.To(region)},
				ManagementPolicies: &[]eksv1beta1.ClusterSpecManagementPoliciesItem{"*"},
			},
		},
		"configuration-aws-eks-kubernetescluster",
		map[string]any{
			"atProvider": map[string]any{"id": "test-kubernetes-cluster"},
			"conditions": []any{
				map[string]any{"lastTransitionTime": "2026-01-01T00:00:00Z", "reason": "Available", "status": "True", "type": "Ready"},
				map[string]any{"lastTransitionTime": "2026-01-01T00:00:00Z", "reason": "ReconcileSuccess", "status": "True", "type": "Synced"},
			},
		},
	)

	policies := []eksv1beta1.ClusterSpecManagementPoliciesItem{}
	for _, p := range nonDefault {
		policies = append(policies, eksv1beta1.ClusterSpecManagementPoliciesItem(p))
	}

	return build([]testCase{{
		name:     "eks-clusterauth-pins-default-management-policy",
		xr:       x,
		observed: []any{readyCluster},
		asserts: []any{
			eksv1beta1.ClusterAuth{
				APIVersion: ptr.To(eksv1beta1.ClusterAuthAPIVersioneksAwsMUpboundIoV1Beta1),
				Kind:       ptr.To(eksv1beta1.ClusterAuthKindClusterAuth),
				Metadata:   annotated("kubernetesClusterAuth", nil),
				Spec: &eksv1beta1.ClusterAuthSpec{
					// The refresh period is the model's default, which the function sets as well.
					ForProvider:        &eksv1beta1.ClusterAuthSpecForProvider{Region: ptr.To(region), RefreshPeriod: ptr.To("10m0s")},
					ManagementPolicies: &[]eksv1beta1.ClusterAuthSpecManagementPoliciesItem{"*"},
				},
			},
			eksv1beta1.Cluster{
				APIVersion: ptr.To(eksv1beta1.ClusterAPIVersioneksAwsMUpboundIoV1Beta1),
				Kind:       ptr.To(eksv1beta1.ClusterKindCluster),
				Metadata:   annotated("kubernetesCluster", nil),
				Spec: &eksv1beta1.ClusterSpec{
					ForProvider:        &eksv1beta1.ClusterSpecForProvider{Region: ptr.To(region)},
					ManagementPolicies: &policies,
				},
			},
		},
	}}, 60)
}
