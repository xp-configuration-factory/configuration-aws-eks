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
	// AWS refuses an access entry for a cluster it doesn't have yet, and the
	// provider doesn't retry the creation. The policy is associated with the
	// entry, which must exist.
	entry, policy := keyAccessEntry(in.principalArn), keyAccessPolicyAssociation(in.principalArn)
	models := map[resource.Name]any{}
	var messages []string
	if in.createAfter(entry, keyCluster) {
		models[entry] = accessEntry(in)
	} else {
		messages = append(messages, waitsFor(entry, keyCluster))
	}
	if in.createAfter(policy, keyCluster, entry) {
		models[policy] = accessPolicyAssociation(in)
	} else {
		messages = append(messages, waitsFor(policy, keyCluster, entry))
	}
	resources, err := toComposedResources(models)
	return built{resources: resources, messages: messages}, err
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
