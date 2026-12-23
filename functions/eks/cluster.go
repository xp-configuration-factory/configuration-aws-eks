package main

import (
	"fmt"

	"k8s.io/utils/ptr"

	"github.com/crossplane/function-sdk-go/resource"

	metav1 "dev.upbound.io/models/io/k8s/meta/v1"
	ec2v1beta1 "dev.upbound.io/models/io/upbound/m/aws/ec2/v1beta1"
	eksv1beta1 "dev.upbound.io/models/io/upbound/m/aws/eks/v1beta1"
)

const (
	roleLabel        = "role"
	roleControlPlane = "controlplane"
)

// cluster is the EKS cluster, its role, its kubeconfig and the security group
// that EKS creates for it.
type cluster struct{ noValidate }

func (cluster) Build(in *input) (built, error) {
	models := map[resource.Name]any{
		keyControlPlaneRole: iamRole(in, keyControlPlaneRole, "eks-controlplane", roleControlPlane, controlPlaneTrustPolicy,
			"arn:aws:iam::aws:policy/AmazonEKSClusterPolicy"),
		keyCluster: eksCluster(in),
	}
	var messages []string
	if in.clusterSecurityGroupID != "" {
		models[keyClusterSecurityGroup] = clusterSecurityGroup(in)
	} else {
		messages = append(messages, fmt.Sprintf("%s is composed once %s reports its security group id", keyClusterSecurityGroup, keyCluster))
	}
	if in.createAfter(keyClusterAuth, keyCluster) {
		models[keyClusterAuth] = clusterAuth(in)
	} else {
		messages = append(messages, waitsFor(keyClusterAuth, keyCluster))
	}
	resources, err := toComposedResources(models)
	return built{
		resources: resources,
		messages:  messages,
		edges: []usageEdge{
			{Of: keyCluster, By: keyProviderConfigHelm},
			{Of: keyCluster, By: keyProviderConfigKubernetes},
			{Of: keyClusterAuth, By: keyProviderConfigHelm},
			{Of: keyClusterAuth, By: keyProviderConfigKubernetes},
		},
	}, err
}

func eksCluster(in *input) *eksv1beta1.Cluster {
	return &eksv1beta1.Cluster{
		APIVersion: ptr.To(eksv1beta1.ClusterAPIVersioneksAwsMUpboundIoV1Beta1),
		Kind:       ptr.To(eksv1beta1.ClusterKindCluster),
		Metadata:   in.namedMetadata(keyCluster, "eks"),
		Spec: &eksv1beta1.ClusterSpec{
			ManagementPolicies: policies[eksv1beta1.ClusterSpecManagementPoliciesItem](in.parameters),
			ProviderConfigRef:  providerConfigRef[eksv1beta1.ClusterSpecProviderConfigRef](in.parameters),
			// Create-only and never read back: an adopted cluster reports false.
			// In forProvider that difference never resolves and the cluster
			// never becomes ready.
			InitProvider: &eksv1beta1.ClusterSpecInitProvider{
				BootstrapSelfManagedAddons: ptr.To(true),
			},
			ForProvider: &eksv1beta1.ClusterSpecForProvider{
				Region:  ptr.To(in.region),
				Tags:    in.identityTags(keyCluster),
				Version: in.version,
				AccessConfig: &eksv1beta1.ClusterSpecForProviderAccessConfig{
					AuthenticationMode:                      in.authenticationMode,
					BootstrapClusterCreatorAdminPermissions: in.bootstrapClusterCreatorAdmin,
				},
				RoleArnSelector: &eksv1beta1.ClusterSpecForProviderRoleArnSelector{
					MatchControllerRef: ptr.To(true),
					MatchLabels:        &map[string]string{roleLabel: roleControlPlane},
				},
				VpcConfig: &eksv1beta1.ClusterSpecForProviderVpcConfig{
					EndpointPrivateAccess: ptr.To(true),
					SubnetIDSelector: &eksv1beta1.ClusterSpecForProviderVpcConfigSubnetIDSelector{
						MatchLabels: in.publicSubnetLabels(),
					},
				},
			},
		},
	}
}

// clusterSecurityGroup adopts the group that EKS created, to tag it. Its
// external name is always the id the cluster reports.
func clusterSecurityGroup(in *input) *ec2v1beta1.SecurityGroup {
	return &ec2v1beta1.SecurityGroup{
		APIVersion: ptr.To(ec2v1beta1.SecurityGroupAPIVersionec2AwsMUpboundIoV1Beta1),
		Kind:       ptr.To(ec2v1beta1.SecurityGroupKindSecurityGroup),
		Metadata: &metav1.ObjectMeta{
			Annotations: &map[string]string{externalNameAnnotation: in.clusterSecurityGroupID},
		},
		Spec: &ec2v1beta1.SecurityGroupSpec{
			ManagementPolicies: policies[ec2v1beta1.SecurityGroupSpecManagementPoliciesItem](in.parameters),
			ProviderConfigRef:  providerConfigRef[ec2v1beta1.SecurityGroupSpecProviderConfigRef](in.parameters),
			ForProvider: &ec2v1beta1.SecurityGroupSpecForProvider{
				Region: ptr.To(in.region),
				Tags:   &map[string]string{"eks.aws.platform.upbound.io/discovery": in.id},
			},
		},
	}
}

// clusterAuth writes the kubeconfig Secret that the ProviderConfigs use.
func clusterAuth(in *input) *eksv1beta1.ClusterAuth {
	return &eksv1beta1.ClusterAuth{
		APIVersion: ptr.To(eksv1beta1.ClusterAuthAPIVersioneksAwsMUpboundIoV1Beta1),
		Kind:       ptr.To(eksv1beta1.ClusterAuthKindClusterAuth),
		Metadata:   in.metadata(keyClusterAuth),
		Spec: &eksv1beta1.ClusterAuthSpec{
			// Always the default, never the XR's managementPolicies: the
			// provider's controller for this kind rejects any other value and
			// the resource would never sync. There is nothing in AWS to orphan.
			ManagementPolicies: &[]eksv1beta1.ClusterAuthSpecManagementPoliciesItem{"*"},
			ProviderConfigRef:  providerConfigRef[eksv1beta1.ClusterAuthSpecProviderConfigRef](in.parameters),
			ForProvider: &eksv1beta1.ClusterAuthSpecForProvider{
				Region:              ptr.To(in.region),
				ClusterNameSelector: &eksv1beta1.ClusterAuthSpecForProviderClusterNameSelector{MatchControllerRef: ptr.To(true)},
				RefreshPeriod:       ptr.To("10m0s"),
			},
			WriteConnectionSecretToRef: &eksv1beta1.ClusterAuthSpecWriteConnectionSecretToRef{
				Name: ptr.To(in.kubeconfigSecretName()),
			},
		},
	}
}
