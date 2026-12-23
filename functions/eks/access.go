package main

import (
	"k8s.io/utils/ptr"

	"github.com/crossplane/function-sdk-go/resource"

	eksv1beta1 "dev.upbound.io/models/io/upbound/m/aws/eks/v1beta1"
)

// access makes spec.parameters.iam.principalArn an administrator of the
// cluster.
type access struct{ noValidate }

func (access) Build(in *input) (built, error) {
	if in.principalArn == "" {
		return built{}, nil
	}
	resources, err := toComposedResources(map[resource.Name]any{
		keyAccessEntry(in.principalArn):             accessEntry(in),
		keyAccessPolicyAssociation(in.principalArn): accessPolicyAssociation(in),
	})
	return built{resources: resources}, err
}

func accessEntry(in *input) *eksv1beta1.AccessEntry {
	return &eksv1beta1.AccessEntry{
		APIVersion: ptr.To(eksv1beta1.AccessEntryAPIVersioneksAwsMUpboundIoV1Beta1),
		Kind:       ptr.To(eksv1beta1.AccessEntryKindAccessEntry),
		Metadata:   in.metadata(keyAccessEntry(in.principalArn)),
		Spec: &eksv1beta1.AccessEntrySpec{
			ManagementPolicies: policies[eksv1beta1.AccessEntrySpecManagementPoliciesItem](in.parameters),
			ProviderConfigRef:  providerConfigRef[eksv1beta1.AccessEntrySpecProviderConfigRef](in.parameters),
			ForProvider: &eksv1beta1.AccessEntrySpecForProvider{
				Region:              ptr.To(in.region),
				ClusterNameSelector: &eksv1beta1.AccessEntrySpecForProviderClusterNameSelector{MatchControllerRef: ptr.To(true)},
				Type:                ptr.To("STANDARD"),
				PrincipalArn:        ptr.To(in.principalArn),
			},
		},
	}
}

func accessPolicyAssociation(in *input) *eksv1beta1.AccessPolicyAssociation {
	return &eksv1beta1.AccessPolicyAssociation{
		APIVersion: ptr.To(eksv1beta1.AccessPolicyAssociationAPIVersioneksAwsMUpboundIoV1Beta1),
		Kind:       ptr.To(eksv1beta1.AccessPolicyAssociationKindAccessPolicyAssociation),
		Metadata:   in.metadata(keyAccessPolicyAssociation(in.principalArn)),
		Spec: &eksv1beta1.AccessPolicyAssociationSpec{
			ManagementPolicies: policies[eksv1beta1.AccessPolicyAssociationSpecManagementPoliciesItem](in.parameters),
			ProviderConfigRef:  providerConfigRef[eksv1beta1.AccessPolicyAssociationSpecProviderConfigRef](in.parameters),
			ForProvider: &eksv1beta1.AccessPolicyAssociationSpecForProvider{
				Region:               ptr.To(in.region),
				AccessScope:          &eksv1beta1.AccessPolicyAssociationSpecForProviderAccessScope{Type: ptr.To("cluster")},
				ClusterNameSelector:  &eksv1beta1.AccessPolicyAssociationSpecForProviderClusterNameSelector{MatchControllerRef: ptr.To(true)},
				PolicyArn:            ptr.To("arn:aws:eks::aws:cluster-access-policy/AmazonEKSClusterAdminPolicy"),
				PrincipalArnSelector: &eksv1beta1.AccessPolicyAssociationSpecForProviderPrincipalArnSelector{MatchControllerRef: ptr.To(true)},
			},
		},
	}
}
