package main

import (
	"k8s.io/utils/ptr"

	"github.com/crossplane/function-sdk-go/resource"

	eksv1beta1 "dev.upbound.io/models/io/upbound/m/aws/eks/v1beta1"
)

const roleEBSCSIDriver = "ebs-csi-driver"

// ebsCSIDriver is the add-on that provides EBS volumes, with the role it gets
// through EKS Pod Identity.
type ebsCSIDriver struct{ noValidate }

func (ebsCSIDriver) Build(in *input) (built, error) {
	models := map[resource.Name]any{
		keyEBSCSIDriverRole: iamRole(in, keyEBSCSIDriverRole, "ebs-csi", roleEBSCSIDriver, podIdentityTrustPolicy,
			"arn:aws:iam::aws:policy/service-role/AmazonEBSCSIDriverPolicy"),
	}
	var messages []string
	// AWS refuses an association for a cluster it doesn't have yet, and the
	// provider doesn't retry the creation.
	if in.createAfter(keyEBSCSIDriverPodIdentity, keyCluster) {
		models[keyEBSCSIDriverPodIdentity] = ebsCSIDriverPodIdentity(in)
	} else {
		messages = append(messages, waitsFor(keyEBSCSIDriverPodIdentity, keyCluster))
	}
	if in.createAfter(keyEBSCSIDriverAddon, keyEBSCSIDriverPodIdentity, keyNodeGroup) {
		models[keyEBSCSIDriverAddon] = addon(in, keyEBSCSIDriverAddon, "aws-ebs-csi-driver", ptr.To(`{"defaultStorageClass": {"enabled": true}}`))
	} else {
		messages = append(messages, waitsFor(keyEBSCSIDriverAddon, keyEBSCSIDriverPodIdentity, keyNodeGroup))
	}
	resources, err := toComposedResources(models)
	return built{
		resources: resources,
		messages:  messages,
		// The driver deletes the EBS volumes of the PersistentVolumes that
		// in-cluster resources delete. Without it they are left behind.
		edges: []usageEdge{
			{Of: keyEBSCSIDriverAddon, By: keyProviderConfigHelm},
			{Of: keyEBSCSIDriverAddon, By: keyProviderConfigKubernetes},
			{Of: keyEBSCSIDriverPodIdentity, By: keyProviderConfigHelm},
			{Of: keyEBSCSIDriverPodIdentity, By: keyProviderConfigKubernetes},
			{Of: keyEBSCSIDriverRole, By: keyProviderConfigHelm},
			{Of: keyEBSCSIDriverRole, By: keyProviderConfigKubernetes},
		},
	}, err
}

func ebsCSIDriverPodIdentity(in *input) *eksv1beta1.PodIdentityAssociation {
	return &eksv1beta1.PodIdentityAssociation{
		APIVersion: ptr.To(eksv1beta1.PodIdentityAssociationAPIVersioneksAwsMUpboundIoV1Beta1),
		Kind:       ptr.To(eksv1beta1.PodIdentityAssociationKindPodIdentityAssociation),
		Metadata:   in.metadata(keyEBSCSIDriverPodIdentity),
		Spec: &eksv1beta1.PodIdentityAssociationSpec{
			ManagementPolicies: policies[eksv1beta1.PodIdentityAssociationSpecManagementPoliciesItem](in.parameters),
			ProviderConfigRef:  providerConfigRef[eksv1beta1.PodIdentityAssociationSpecProviderConfigRef](in.parameters),
			ForProvider: &eksv1beta1.PodIdentityAssociationSpecForProvider{
				Region:              ptr.To(in.region),
				Tags:                in.identityTags(keyEBSCSIDriverPodIdentity),
				ClusterNameSelector: &eksv1beta1.PodIdentityAssociationSpecForProviderClusterNameSelector{MatchControllerRef: ptr.To(true)},
				Namespace:           ptr.To("kube-system"), // in the EKS cluster
				ServiceAccount:      ptr.To("ebs-csi-controller-sa"),
				RoleArnSelector: &eksv1beta1.PodIdentityAssociationSpecForProviderRoleArnSelector{
					MatchControllerRef: ptr.To(true),
					MatchLabels:        &map[string]string{roleLabel: roleEBSCSIDriver},
				},
			},
		},
	}
}
