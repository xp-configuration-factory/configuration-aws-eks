package main

// The security group EKS creates for the cluster, imported once the cluster reports its id.

import (
	"k8s.io/utils/ptr"

	metav1alpha1 "dev.upbound.io/models/io/upbound/dev/meta/v1alpha1"
	ec2v1beta1 "dev.upbound.io/models/io/upbound/m/aws/ec2/v1beta1"
	eksv1beta1 "dev.upbound.io/models/io/upbound/m/aws/eks/v1beta1"
	platformawsv1alpha1 "dev.upbound.io/models/io/upbound/platform/aws/v1alpha1"
)

func clusterSecurityGroupTests() []metav1alpha1.CompositionTest {
	x := xr(
		accessConfig(platformawsv1alpha1.EKSSpecParametersAccessConfigAuthenticationModeAPIANDCONFIGMAP, true),
		principalArn("arn:12345678910-test"),
	)

	kind, name := defaultRef()
	cluster := eksv1beta1.Cluster{
		APIVersion: ptr.To(eksv1beta1.ClusterAPIVersioneksAwsMUpboundIoV1Beta1),
		Kind:       ptr.To(eksv1beta1.ClusterKindCluster),
		Metadata:   meta("kubernetesCluster", nil),
		Spec: &eksv1beta1.ClusterSpec{
			ForProvider: &eksv1beta1.ClusterSpecForProvider{
				Region:       ptr.To(region),
				AccessConfig: &eksv1beta1.ClusterSpecForProviderAccessConfig{AuthenticationMode: ptr.To("API_AND_CONFIG_MAP")},
				RoleArnSelector: &eksv1beta1.ClusterSpecForProviderRoleArnSelector{
					MatchControllerRef: ptr.To(true),
					MatchLabels:        matchLabels(map[string]string{"role": "controlplane"}),
				},
				Version: ptr.To("1.27"),
				VpcConfig: &eksv1beta1.ClusterSpecForProviderVpcConfig{
					EndpointPrivateAccess: ptr.To(true),
					SubnetIDSelector: &eksv1beta1.ClusterSpecForProviderVpcConfigSubnetIDSelector{
						MatchLabels: matchLabels(map[string]string{
							"access": "public",
							"networks.aws.platform.upbound.io/network-id": xrName,
						}),
					},
				},
			},
			ManagementPolicies: &[]eksv1beta1.ClusterSpecManagementPoliciesItem{"*"},
			ProviderConfigRef:  &eksv1beta1.ClusterSpecProviderConfigRef{Kind: &kind, Name: &name},
		},
	}

	imported := securityGroup(
		meta("clusterSecurityGroupImport", nil),
		&ec2v1beta1.SecurityGroupSpecForProvider{
			Region: ptr.To(region),
			Tags:   &map[string]string{"eks.aws.platform.upbound.io/discovery": xrName},
		},
	)
	(*imported.Metadata.Annotations)[externalNameAnnotation] = "sg-12345678910"

	return build([]testCase{{
		name: "test-eks-cluster-security-group",
		xr:   x,
		observed: []any{observed(cluster, "configuration-aws-eks-kubernetescluster", map[string]any{
			"atProvider": map[string]any{"vpcConfig": map[string]any{"clusterSecurityGroupId": "sg-12345678910"}},
		})},
		asserts: []any{x, imported},
	}}, 60)
}
