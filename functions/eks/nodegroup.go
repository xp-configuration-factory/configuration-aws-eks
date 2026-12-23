package main

import (
	"k8s.io/utils/ptr"

	"github.com/crossplane/function-sdk-go/errors"
	"github.com/crossplane/function-sdk-go/resource"

	eksv1beta1 "dev.upbound.io/models/io/upbound/m/aws/eks/v1beta1"
)

const roleNodeGroup = "nodegroup"

// nodeGroup is the managed node group and its role. The nodes wait for the VPC
// CNI, without which they never become ready.
type nodeGroup struct{}

func (nodeGroup) Validate(in *input) error {
	if in.nodeCount == 0 {
		return errors.New("spec.parameters.nodes.count must be at least 1")
	}
	return nil
}

func (nodeGroup) Build(in *input) (built, error) {
	models := map[resource.Name]any{
		keyNodeGroupRole: iamRole(in, keyNodeGroupRole, "eks-nodegroup", roleNodeGroup, nodeGroupTrustPolicy,
			"arn:aws:iam::aws:policy/AmazonEKSWorkerNodePolicy",
			"arn:aws:iam::aws:policy/AmazonEKS_CNI_Policy",
			"arn:aws:iam::aws:policy/service-role/AmazonEBSCSIDriverPolicy",
			"arn:aws:iam::aws:policy/AmazonEC2ContainerRegistryReadOnly",
		),
	}
	var messages []string
	if in.createAfter(keyNodeGroup, keyVPCCNIAddon) {
		models[keyNodeGroup] = eksNodeGroup(in)
	} else {
		messages = append(messages, waitsFor(keyNodeGroup, keyVPCCNIAddon))
	}
	resources, err := toComposedResources(models)
	return built{
		resources: resources,
		messages:  messages,
		edges: []usageEdge{
			{Of: keyNodeGroup, By: keyProviderConfigHelm},
			{Of: keyNodeGroup, By: keyProviderConfigKubernetes},
		},
	}, err
}

func eksNodeGroup(in *input) *eksv1beta1.NodeGroup {
	return &eksv1beta1.NodeGroup{
		APIVersion: ptr.To(eksv1beta1.NodeGroupAPIVersioneksAwsMUpboundIoV1Beta1),
		Kind:       ptr.To(eksv1beta1.NodeGroupKindNodeGroup),
		Metadata:   in.namedMetadata(keyNodeGroup, "ng-public"),
		Spec: &eksv1beta1.NodeGroupSpec{
			ManagementPolicies: policies[eksv1beta1.NodeGroupSpecManagementPoliciesItem](in.parameters),
			ProviderConfigRef:  providerConfigRef[eksv1beta1.NodeGroupSpecProviderConfigRef](in.parameters),
			// The count is only the initial size: an autoscaler may change it.
			InitProvider: &eksv1beta1.NodeGroupSpecInitProvider{
				ScalingConfig: &eksv1beta1.NodeGroupSpecInitProviderScalingConfig{
					DesiredSize: ptr.To(float32(in.nodeCount)),
				},
			},
			ForProvider: &eksv1beta1.NodeGroupSpecForProvider{
				Region:              ptr.To(in.region),
				Tags:                in.identityTags(keyNodeGroup),
				ClusterNameSelector: &eksv1beta1.NodeGroupSpecForProviderClusterNameSelector{MatchControllerRef: ptr.To(true)},
				NodeRoleArnSelector: &eksv1beta1.NodeGroupSpecForProviderNodeRoleArnSelector{
					MatchControllerRef: ptr.To(true),
					MatchLabels:        &map[string]string{roleLabel: roleNodeGroup},
				},
				ScalingConfig: &eksv1beta1.NodeGroupSpecForProviderScalingConfig{
					MaxSize: ptr.To[float32](100),
					MinSize: ptr.To[float32](1),
				},
				InstanceTypes: &[]string{in.instanceType},
				SubnetIDSelector: &eksv1beta1.NodeGroupSpecForProviderSubnetIDSelector{
					MatchLabels: in.publicSubnetLabels(),
				},
			},
		},
	}
}
