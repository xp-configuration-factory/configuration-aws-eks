package main

import (
	"k8s.io/utils/ptr"

	"github.com/crossplane/function-sdk-go/resource"

	eksv1beta1 "dev.upbound.io/models/io/upbound/m/aws/eks/v1beta1"
)

// addons are the EKS add-ons every cluster needs: networking, and the agent
// that gives pods their IAM roles.
type addons struct{ noValidate }

func (addons) Build(in *input) (built, error) {
	models := map[resource.Name]any{}
	var messages []string
	if in.createAfter(keyVPCCNIAddon, keyClusterAuth) {
		models[keyVPCCNIAddon] = addon(in, keyVPCCNIAddon, "vpc-cni", ptr.To(`{"env": {"AWS_VPC_K8S_CNI_CUSTOM_NETWORK_CFG":"false"}}`))
	} else {
		messages = append(messages, waitsFor(keyVPCCNIAddon, keyClusterAuth))
	}
	if in.createAfter(keyPodIdentityAgentAddon, keyNodeGroup) {
		models[keyPodIdentityAgentAddon] = addon(in, keyPodIdentityAgentAddon, "eks-pod-identity-agent", nil)
	} else {
		messages = append(messages, waitsFor(keyPodIdentityAgentAddon, keyNodeGroup))
	}
	resources, err := toComposedResources(models)
	return built{
		resources: resources,
		messages:  messages,
		// The EBS CSI driver gets its credentials from the agent.
		edges: []usageEdge{
			{Of: keyPodIdentityAgentAddon, By: keyProviderConfigHelm},
			{Of: keyPodIdentityAgentAddon, By: keyProviderConfigKubernetes},
		},
	}, err
}

func addon(in *input, key resource.Name, name string, configuration *string) *eksv1beta1.Addon {
	return &eksv1beta1.Addon{
		APIVersion: ptr.To(eksv1beta1.AddonAPIVersioneksAwsMUpboundIoV1Beta1),
		Kind:       ptr.To(eksv1beta1.AddonKindAddon),
		Metadata:   in.metadata(key),
		Spec: &eksv1beta1.AddonSpec{
			ManagementPolicies: policies[eksv1beta1.AddonSpecManagementPoliciesItem](in.parameters),
			ProviderConfigRef:  providerConfigRef[eksv1beta1.AddonSpecProviderConfigRef](in.parameters),
			ForProvider: &eksv1beta1.AddonSpecForProvider{
				Region:              ptr.To(in.region),
				AddonName:           ptr.To(name),
				ClusterNameSelector: &eksv1beta1.AddonSpecForProviderClusterNameSelector{MatchControllerRef: ptr.To(true)},
				ConfigurationValues: configuration,
			},
		},
	}
}
