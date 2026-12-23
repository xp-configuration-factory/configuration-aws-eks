package main

// Adopting existing AWS objects and naming the composed resources.

import (
	"k8s.io/utils/ptr"

	metav1 "dev.upbound.io/models/io/k8s/meta/v1"
	metav1alpha1 "dev.upbound.io/models/io/upbound/dev/meta/v1alpha1"
	eksv1beta1 "dev.upbound.io/models/io/upbound/m/aws/eks/v1beta1"
	iamv1beta1 "dev.upbound.io/models/io/upbound/m/aws/iam/v1beta1"
	platformawsv1alpha1 "dev.upbound.io/models/io/upbound/platform/aws/v1alpha1"
)

// observedReadyCluster is a cluster that is Ready: what names it (the PodIdentityAssociation) is composed only then.
func observedReadyCluster() map[string]any {
	c := observedCluster("configuration-aws-eks-kubernetescluster")
	c["status"] = map[string]any{
		"atProvider": map[string]any{"id": "test-kubernetes-cluster"},
		"conditions": readyConditions(),
	}
	return c
}

// observedCluster is a cluster that reports its id, under the given name. status.eks.clusterName is copied from its
// metadata.name, so it has to track whichever naming mode is in force. The status is only populated from observed
// composed resources, so these cases feed one in rather than relying on a first-pass render.
func observedCluster(clusterName string) map[string]any {
	c := eksv1beta1.Cluster{
		APIVersion: ptr.To(eksv1beta1.ClusterAPIVersioneksAwsMUpboundIoV1Beta1),
		Kind:       ptr.To(eksv1beta1.ClusterKindCluster),
		Metadata:   annotated("kubernetesCluster", nil),
		Spec: &eksv1beta1.ClusterSpec{
			ForProvider:        &eksv1beta1.ClusterSpecForProvider{Region: ptr.To(region)},
			ManagementPolicies: &[]eksv1beta1.ClusterSpecManagementPoliciesItem{"*"},
		},
	}
	return observed(c, clusterName, map[string]any{"atProvider": map[string]any{"id": "test-kubernetes-cluster"}})
}

func adoptionTests() []metav1alpha1.CompositionTest {
	generated := xr()
	deterministic := xr(naming(platformawsv1alpha1.EKSSpecParametersNamingDeterministic))

	cases := []testCase{
		// An injected external-name makes Crossplane observe the existing AWS object instead of creating a duplicate.
		// The PodIdentityAssociation's identifier is assigned by AWS and cannot be predicted, so a control plane with
		// no prior state has no other way to adopt it. Resources absent from the map are unaffected.
		{
			name:     "eks-external-names",
			xr:       xr(externalNames(map[string]string{"ebsCSIDriverPodIdentityAssociation": "a-abcdefghij1234567"})),
			observed: []any{observedReadyCluster()},
			asserts: []any{
				eksv1beta1.PodIdentityAssociation{
					APIVersion: ptr.To(eksv1beta1.PodIdentityAssociationAPIVersioneksAwsMUpboundIoV1Beta1),
					Kind:       ptr.To(eksv1beta1.PodIdentityAssociationKindPodIdentityAssociation),
					Metadata: annotated("ebsCSIDriverPodIdentityAssociation", map[string]string{
						externalNameAnnotation: "a-abcdefghij1234567",
					}),
					Spec: &eksv1beta1.PodIdentityAssociationSpec{
						ForProvider:        &eksv1beta1.PodIdentityAssociationSpecForProvider{Region: ptr.To(region)},
						ManagementPolicies: &[]eksv1beta1.PodIdentityAssociationSpecManagementPoliciesItem{"*"},
					},
				},
			},
		},
		// Backward compatibility. With naming unset the XRD defaults it to Generated, which must emit no metadata.name
		// at all: Crossplane assigns generateName plus a random suffix, exactly as it does today. A composed resource
		// that gained a name here would be destroyed and recreated on every consumer that bumps this configuration.
		{
			name: "eks-naming-generated-is-unnamed",
			xr:   generated,
			asserts: []any{
				eksv1beta1.Cluster{
					APIVersion: ptr.To(eksv1beta1.ClusterAPIVersioneksAwsMUpboundIoV1Beta1),
					Kind:       ptr.To(eksv1beta1.ClusterKindCluster),
					Metadata: &metav1.ObjectMeta{
						Annotations:  &map[string]string{resourceNameAnnotation: "kubernetesCluster"},
						GenerateName: ptr.To(genName),
					},
					Spec: &eksv1beta1.ClusterSpec{
						ForProvider:        &eksv1beta1.ClusterSpecForProvider{Region: ptr.To(region)},
						ManagementPolicies: &[]eksv1beta1.ClusterSpecManagementPoliciesItem{"*"},
					},
				},
			},
		},
		{
			name: "eks-naming-deterministic",
			xr:   deterministic,
			asserts: []any{
				namedCluster("configuration-aws-eks-eks"),
				namedRole("controlplaneRole", "configuration-aws-eks-eks-controlplane"),
				namedRole("nodegroupRole", "configuration-aws-eks-eks-nodegroup"),
				namedRole("ebsCSIDriverRole", "configuration-aws-eks-ebs-csi"),
			},
		},
		{
			name:     "eks-status-cluster-name-generated",
			xr:       generated,
			observed: []any{observedCluster("configuration-aws-eks-7f8797638036")},
			asserts:  []any{withClusterName(generated, "configuration-aws-eks-7f8797638036")},
		},
		{
			name:     "eks-status-cluster-name-deterministic",
			xr:       deterministic,
			observed: []any{observedCluster("configuration-aws-eks-eks")},
			asserts:  []any{withClusterName(deterministic, "configuration-aws-eks-eks")},
		},
	}
	return build(cases, 60)
}

func namedCluster(name string) eksv1beta1.Cluster {
	return eksv1beta1.Cluster{
		APIVersion: ptr.To(eksv1beta1.ClusterAPIVersioneksAwsMUpboundIoV1Beta1),
		Kind:       ptr.To(eksv1beta1.ClusterKindCluster),
		Metadata: &metav1.ObjectMeta{
			Annotations: &map[string]string{resourceNameAnnotation: "kubernetesCluster"},
			Name:        ptr.To(name),
		},
		Spec: &eksv1beta1.ClusterSpec{
			ForProvider:        &eksv1beta1.ClusterSpecForProvider{Region: ptr.To(region)},
			ManagementPolicies: &[]eksv1beta1.ClusterSpecManagementPoliciesItem{"*"},
		},
	}
}

func namedRole(resourceName, name string) iamv1beta1.Role {
	return iamv1beta1.Role{
		APIVersion: ptr.To(iamv1beta1.RoleAPIVersioniamAwsMUpboundIoV1Beta1),
		Kind:       ptr.To(iamv1beta1.RoleKindRole),
		Metadata: &metav1.ObjectMeta{
			Annotations: &map[string]string{resourceNameAnnotation: resourceName},
			Name:        ptr.To(name),
		},
		Spec: &iamv1beta1.RoleSpec{
			ForProvider:        &iamv1beta1.RoleSpecForProvider{},
			ManagementPolicies: &[]iamv1beta1.RoleSpecManagementPoliciesItem{"*"},
		},
	}
}

func build(cases []testCase, timeout int) []metav1alpha1.CompositionTest {
	tests := make([]metav1alpha1.CompositionTest, 0, len(cases))
	for _, c := range cases {
		c.timeout = timeout
		tests = append(tests, c.build())
	}
	return tests
}
