package main

// The typed expectations: the XR and the managed resources the function composes, built from the generated models so
// that a misspelt or mis-shaped field does not compile. A Go model sets only what is written, so every default the
// models of the previous test language filled in (the XRD's parameter defaults on the XR, managementPolicies and
// providerConfigRef on a managed resource) is written out here.

import (
	"k8s.io/utils/ptr"

	helmv1beta1 "dev.upbound.io/models/io/crossplane/m/helm/v1beta1"
	k8sv1alpha1 "dev.upbound.io/models/io/crossplane/m/kubernetes/v1alpha1"
	metav1 "dev.upbound.io/models/io/k8s/meta/v1"
	ec2v1beta1 "dev.upbound.io/models/io/upbound/m/aws/ec2/v1beta1"
	eksv1beta1 "dev.upbound.io/models/io/upbound/m/aws/eks/v1beta1"
	iamv1beta1 "dev.upbound.io/models/io/upbound/m/aws/iam/v1beta1"
	platformawsv1alpha1 "dev.upbound.io/models/io/upbound/platform/aws/v1alpha1"
)

const (
	xrName    = "configuration-aws-eks"
	namespace = "default"
	region    = "us-west-2"
	genName   = xrName + "-"

	resourceNameAnnotation = "crossplane.io/composition-resource-name"
	externalNameAnnotation = "crossplane.io/external-name"
	compositeLabel         = "crossplane.io/composite"
)

// params edits the parameters of an XR.
type params func(*platformawsv1alpha1.EKSSpecParameters)

// xr is the EKS composite with every parameter the XRD defaults written out, and the edits applied on top.
func xr(edits ...params) platformawsv1alpha1.EKS {
	p := &platformawsv1alpha1.EKSSpecParameters{
		ID:                 ptr.To(xrName),
		Region:             ptr.To(region),
		Nodes:              &platformawsv1alpha1.EKSSpecParametersNodes{Count: ptr.To(1), InstanceType: ptr.To("t3.small")},
		Naming:             ptr.To(platformawsv1alpha1.EKSSpecParametersNamingGenerated),
		ProviderConfigName: ptr.To("default"),
		Version:            ptr.To(platformawsv1alpha1.EKSSpecParametersVersion134),
	}
	for _, e := range edits {
		e(p)
	}
	return platformawsv1alpha1.EKS{
		APIVersion: ptr.To(platformawsv1alpha1.EKSApiVersionawsPlatformUpboundIoV1Alpha1),
		Kind:       ptr.To(platformawsv1alpha1.EKSKindEKS),
		Metadata:   &metav1.ObjectMeta{Name: ptr.To(xrName), Namespace: ptr.To(namespace)},
		Spec:       &platformawsv1alpha1.EKSSpec{Parameters: p},
	}
}

func naming(n platformawsv1alpha1.EKSSpecParametersNaming) params {
	return func(p *platformawsv1alpha1.EKSSpecParameters) { p.Naming = &n }
}

func accessConfig(mode platformawsv1alpha1.EKSSpecParametersAccessConfigAuthenticationMode, bootstrap bool) params {
	return func(p *platformawsv1alpha1.EKSSpecParameters) {
		p.AccessConfig = &platformawsv1alpha1.EKSSpecParametersAccessConfig{
			AuthenticationMode:                      &mode,
			BootstrapClusterCreatorAdminPermissions: &bootstrap,
		}
	}
}

func principalArn(arn string) params {
	return func(p *platformawsv1alpha1.EKSSpecParameters) {
		p.Iam = &platformawsv1alpha1.EKSSpecParametersIam{PrincipalArn: &arn}
	}
}

func externalNames(names map[string]string) params {
	return func(p *platformawsv1alpha1.EKSSpecParameters) { p.ExternalNames = &names }
}

func managementPolicies(policies ...string) params {
	return func(p *platformawsv1alpha1.EKSSpecParameters) {
		items := []platformawsv1alpha1.EKSSpecParametersManagementPoliciesItem{}
		for _, policy := range policies {
			items = append(items, platformawsv1alpha1.EKSSpecParametersManagementPoliciesItem(policy))
		}
		p.ManagementPolicies = &items
	}
}

// withClusterName is the XR as the function reports it once the cluster is observed.
func withClusterName(x platformawsv1alpha1.EKS, name string) platformawsv1alpha1.EKS {
	x.Status = &platformawsv1alpha1.EKSStatus{Eks: &platformawsv1alpha1.EKSStatusEks{"clusterName": name}}
	return x
}

// meta is the identity of a composed resource: its composition resource name, the generated name and the label that
// ties it to the composite.
func meta(resourceName string, labels map[string]string) *metav1.ObjectMeta {
	l := map[string]string{compositeLabel: xrName}
	for k, v := range labels {
		l[k] = v
	}
	return &metav1.ObjectMeta{
		Annotations:  &map[string]string{resourceNameAnnotation: resourceName},
		GenerateName: ptr.To(genName),
		Labels:       &l,
	}
}

// annotated is a metadata block that names the composition resource and nothing else.
func annotated(resourceName string, more map[string]string) *metav1.ObjectMeta {
	a := map[string]string{resourceNameAnnotation: resourceName}
	for k, v := range more {
		a[k] = v
	}
	return &metav1.ObjectMeta{Annotations: &a}
}

func tags(resourceName string) *map[string]string {
	return &map[string]string{"upbound.io/ctp-id": xrName, "upbound.io/ctp-resource": resourceName}
}

func matchLabels(l map[string]string) *map[string]string { return &l }

var (
	allPolicies = []string{"*"}
	defaultRef  = func() (string, string) { return "ProviderConfig", "default" }
)

// ---------------------------------------------------------------------------------------------------------------------
// EKS

func cluster(m *metav1.ObjectMeta, forProvider *eksv1beta1.ClusterSpecForProvider) eksv1beta1.Cluster {
	kind, name := defaultRef()
	return eksv1beta1.Cluster{
		APIVersion: ptr.To(eksv1beta1.ClusterAPIVersioneksAwsMUpboundIoV1Beta1),
		Kind:       ptr.To(eksv1beta1.ClusterKindCluster),
		Metadata:   m,
		Spec: &eksv1beta1.ClusterSpec{
			ForProvider:        forProvider,
			ManagementPolicies: &[]eksv1beta1.ClusterSpecManagementPoliciesItem{"*"},
			ProviderConfigRef:  &eksv1beta1.ClusterSpecProviderConfigRef{Kind: &kind, Name: &name},
		},
	}
}

// seqCluster is the cluster of the example XR: the control plane with its own role and the public subnets.
func seqCluster() eksv1beta1.Cluster {
	c := cluster(meta("kubernetesCluster", nil), &eksv1beta1.ClusterSpecForProvider{
		Region: ptr.To(region),
		Tags:   tags("kubernetesCluster"),
		AccessConfig: &eksv1beta1.ClusterSpecForProviderAccessConfig{
			AuthenticationMode: ptr.To("API_AND_CONFIG_MAP"),
		},
		RoleArnSelector: &eksv1beta1.ClusterSpecForProviderRoleArnSelector{
			MatchControllerRef: ptr.To(true),
			MatchLabels:        matchLabels(map[string]string{"role": "controlplane"}),
		},
		VpcConfig: &eksv1beta1.ClusterSpecForProviderVpcConfig{
			EndpointPrivateAccess: ptr.To(true),
			SubnetIDSelector: &eksv1beta1.ClusterSpecForProviderVpcConfigSubnetIDSelector{
				MatchLabels: matchLabels(map[string]string{
					"access": "public",
					"networks.aws.platform.upbound.io/network-id": xrName,
				}),
			},
		},
	})
	// Must stay in initProvider: only init-exclusive keys are filtered out of upjet's update diff, which is what
	// makes an adopted cluster sync.
	c.Spec.InitProvider = &eksv1beta1.ClusterSpecInitProvider{BootstrapSelfManagedAddons: ptr.To(true)}
	return c
}

func clusterAuth(m *metav1.ObjectMeta, forProvider *eksv1beta1.ClusterAuthSpecForProvider, policies []string, secret *eksv1beta1.ClusterAuthSpecWriteConnectionSecretToRef) eksv1beta1.ClusterAuth {
	kind, name := defaultRef()
	items := []eksv1beta1.ClusterAuthSpecManagementPoliciesItem{}
	for _, p := range policies {
		items = append(items, eksv1beta1.ClusterAuthSpecManagementPoliciesItem(p))
	}
	return eksv1beta1.ClusterAuth{
		APIVersion: ptr.To(eksv1beta1.ClusterAuthAPIVersioneksAwsMUpboundIoV1Beta1),
		Kind:       ptr.To(eksv1beta1.ClusterAuthKindClusterAuth),
		Metadata:   m,
		Spec: &eksv1beta1.ClusterAuthSpec{
			ForProvider:                forProvider,
			ManagementPolicies:         &items,
			ProviderConfigRef:          &eksv1beta1.ClusterAuthSpecProviderConfigRef{Kind: &kind, Name: &name},
			WriteConnectionSecretToRef: secret,
		},
	}
}

func seqClusterAuth() eksv1beta1.ClusterAuth {
	return clusterAuth(meta("kubernetesClusterAuth", nil), &eksv1beta1.ClusterAuthSpecForProvider{
		ClusterNameSelector: &eksv1beta1.ClusterAuthSpecForProviderClusterNameSelector{MatchControllerRef: ptr.To(true)},
		RefreshPeriod:       ptr.To("10m0s"),
		Region:              ptr.To(region),
	}, allPolicies, &eksv1beta1.ClusterAuthSpecWriteConnectionSecretToRef{Name: ptr.To(xrName + "-ekscluster")})
}

func addon(resourceName, addonName string, configurationValues *string) eksv1beta1.Addon {
	kind, name := defaultRef()
	return eksv1beta1.Addon{
		APIVersion: ptr.To(eksv1beta1.AddonAPIVersioneksAwsMUpboundIoV1Beta1),
		Kind:       ptr.To(eksv1beta1.AddonKindAddon),
		Metadata:   meta(resourceName, nil),
		Spec: &eksv1beta1.AddonSpec{
			ForProvider: &eksv1beta1.AddonSpecForProvider{
				AddonName:           ptr.To(addonName),
				ClusterNameSelector: &eksv1beta1.AddonSpecForProviderClusterNameSelector{MatchControllerRef: ptr.To(true)},
				ConfigurationValues: configurationValues,
				Region:              ptr.To(region),
			},
			ManagementPolicies: &[]eksv1beta1.AddonSpecManagementPoliciesItem{"*"},
			ProviderConfigRef:  &eksv1beta1.AddonSpecProviderConfigRef{Kind: &kind, Name: &name},
		},
	}
}

func vpcCniAddon() eksv1beta1.Addon {
	return addon("vpc-cni-addon", "vpc-cni", ptr.To(`{"env": {"AWS_VPC_K8S_CNI_CUSTOM_NETWORK_CFG":"false"}}`))
}

func ebsCsiDriverAddon() eksv1beta1.Addon {
	return addon("aws-ebs-csi-driver-addon", "aws-ebs-csi-driver", nil)
}

func podIdentityAgentAddon() eksv1beta1.Addon {
	return addon("eks-pod-identity-agent-addon", "eks-pod-identity-agent", nil)
}

func nodeGroupPublic() eksv1beta1.NodeGroup {
	kind, name := defaultRef()
	return eksv1beta1.NodeGroup{
		APIVersion: ptr.To(eksv1beta1.NodeGroupAPIVersioneksAwsMUpboundIoV1Beta1),
		Kind:       ptr.To(eksv1beta1.NodeGroupKindNodeGroup),
		Metadata:   meta("nodeGroupPublic", nil),
		Spec: &eksv1beta1.NodeGroupSpec{
			ForProvider: &eksv1beta1.NodeGroupSpecForProvider{
				Region:              ptr.To(region),
				Tags:                tags("nodeGroupPublic"),
				ClusterNameSelector: &eksv1beta1.NodeGroupSpecForProviderClusterNameSelector{MatchControllerRef: ptr.To(true)},
				NodeRoleArnSelector: &eksv1beta1.NodeGroupSpecForProviderNodeRoleArnSelector{
					MatchControllerRef: ptr.To(true),
					MatchLabels:        matchLabels(map[string]string{"role": "nodegroup"}),
				},
				ScalingConfig: &eksv1beta1.NodeGroupSpecForProviderScalingConfig{MaxSize: ptr.To[float32](100), MinSize: ptr.To[float32](1)},
				InstanceTypes: &[]string{"t3.small"},
				SubnetIDSelector: &eksv1beta1.NodeGroupSpecForProviderSubnetIDSelector{
					MatchLabels: matchLabels(map[string]string{
						"networks.aws.platform.upbound.io/network-id": xrName,
						"access": "public",
					}),
				},
			},
			InitProvider:       &eksv1beta1.NodeGroupSpecInitProvider{ScalingConfig: &eksv1beta1.NodeGroupSpecInitProviderScalingConfig{DesiredSize: ptr.To[float32](1)}},
			ManagementPolicies: &[]eksv1beta1.NodeGroupSpecManagementPoliciesItem{"*"},
			ProviderConfigRef:  &eksv1beta1.NodeGroupSpecProviderConfigRef{Kind: &kind, Name: &name},
		},
	}
}

func ebsCsiPodIdentityAssociation() eksv1beta1.PodIdentityAssociation {
	kind, name := defaultRef()
	return eksv1beta1.PodIdentityAssociation{
		APIVersion: ptr.To(eksv1beta1.PodIdentityAssociationAPIVersioneksAwsMUpboundIoV1Beta1),
		Kind:       ptr.To(eksv1beta1.PodIdentityAssociationKindPodIdentityAssociation),
		Metadata:   meta("ebsCSIDriverPodIdentityAssociation", nil),
		Spec: &eksv1beta1.PodIdentityAssociationSpec{
			ForProvider: &eksv1beta1.PodIdentityAssociationSpecForProvider{
				Region:              ptr.To(region),
				Tags:                tags("ebsCSIDriverPodIdentityAssociation"),
				ClusterNameSelector: &eksv1beta1.PodIdentityAssociationSpecForProviderClusterNameSelector{MatchControllerRef: ptr.To(true)},
				Namespace:           ptr.To("kube-system"),
				ServiceAccount:      ptr.To("ebs-csi-controller-sa"),
				RoleArnSelector: &eksv1beta1.PodIdentityAssociationSpecForProviderRoleArnSelector{
					MatchControllerRef: ptr.To(true),
					MatchLabels:        matchLabels(map[string]string{"role": "ebs-csi-driver"}),
				},
			},
			ManagementPolicies: &[]eksv1beta1.PodIdentityAssociationSpecManagementPoliciesItem{"*"},
			ProviderConfigRef:  &eksv1beta1.PodIdentityAssociationSpecProviderConfigRef{Kind: &kind, Name: &name},
		},
	}
}

func accessEntry(m *metav1.ObjectMeta, arn string) eksv1beta1.AccessEntry {
	kind, name := defaultRef()
	return eksv1beta1.AccessEntry{
		APIVersion: ptr.To(eksv1beta1.AccessEntryAPIVersioneksAwsMUpboundIoV1Beta1),
		Kind:       ptr.To(eksv1beta1.AccessEntryKindAccessEntry),
		Metadata:   m,
		Spec: &eksv1beta1.AccessEntrySpec{
			ForProvider: &eksv1beta1.AccessEntrySpecForProvider{
				ClusterNameSelector: &eksv1beta1.AccessEntrySpecForProviderClusterNameSelector{MatchControllerRef: ptr.To(true)},
				Region:              ptr.To(region),
				Type:                ptr.To("STANDARD"),
				PrincipalArn:        ptr.To(arn),
			},
			ManagementPolicies: &[]eksv1beta1.AccessEntrySpecManagementPoliciesItem{"*"},
			ProviderConfigRef:  &eksv1beta1.AccessEntrySpecProviderConfigRef{Kind: &kind, Name: &name},
		},
	}
}

func accessPolicyAssociation(m *metav1.ObjectMeta) eksv1beta1.AccessPolicyAssociation {
	kind, name := defaultRef()
	return eksv1beta1.AccessPolicyAssociation{
		APIVersion: ptr.To(eksv1beta1.AccessPolicyAssociationAPIVersioneksAwsMUpboundIoV1Beta1),
		Kind:       ptr.To(eksv1beta1.AccessPolicyAssociationKindAccessPolicyAssociation),
		Metadata:   m,
		Spec: &eksv1beta1.AccessPolicyAssociationSpec{
			ForProvider: &eksv1beta1.AccessPolicyAssociationSpecForProvider{
				ClusterNameSelector:  &eksv1beta1.AccessPolicyAssociationSpecForProviderClusterNameSelector{MatchControllerRef: ptr.To(true)},
				Region:               ptr.To(region),
				AccessScope:          &eksv1beta1.AccessPolicyAssociationSpecForProviderAccessScope{Type: ptr.To("cluster")},
				PolicyArn:            ptr.To("arn:aws:eks::aws:cluster-access-policy/AmazonEKSClusterAdminPolicy"),
				PrincipalArnSelector: &eksv1beta1.AccessPolicyAssociationSpecForProviderPrincipalArnSelector{MatchControllerRef: ptr.To(true)},
			},
			ManagementPolicies: &[]eksv1beta1.AccessPolicyAssociationSpecManagementPoliciesItem{"*"},
			ProviderConfigRef:  &eksv1beta1.AccessPolicyAssociationSpecProviderConfigRef{Kind: &kind, Name: &name},
		},
	}
}

// ---------------------------------------------------------------------------------------------------------------------
// IAM and EC2

func role(resourceName, roleLabel, assumeRolePolicy string, policyArns ...string) iamv1beta1.Role {
	kind, name := defaultRef()
	return iamv1beta1.Role{
		APIVersion: ptr.To(iamv1beta1.RoleAPIVersioniamAwsMUpboundIoV1Beta1),
		Kind:       ptr.To(iamv1beta1.RoleKindRole),
		Metadata:   meta(resourceName, map[string]string{"role": roleLabel}),
		Spec: &iamv1beta1.RoleSpec{
			ForProvider: &iamv1beta1.RoleSpecForProvider{
				AssumeRolePolicy:    ptr.To(assumeRolePolicy),
				ForceDetachPolicies: ptr.To(true),
				Tags:                tags(resourceName),
				ManagedPolicyArns:   &policyArns,
			},
			ManagementPolicies: &[]iamv1beta1.RoleSpecManagementPoliciesItem{"*"},
			ProviderConfigRef:  &iamv1beta1.RoleSpecProviderConfigRef{Kind: &kind, Name: &name},
		},
	}
}

// The trust policies keep the whitespace of the function's output, which the assertion compares verbatim.
const (
	controlPlaneTrust = `{
    "Version": "2012-10-17",
    "Statement": [
        {
            "Effect": "Allow",
            "Principal": {
                "Service": [
                    "eks.amazonaws.com"
                ]
            },
            "Action": [
                "sts:AssumeRole"
            ]
        }
    ]
  }
`
	nodeGroupTrust = `{
    "Version": "2012-10-17",
    "Statement": [
        {
            "Effect": "Allow",
            "Principal": {
                "Service": [
                    "ec2.amazonaws.com"
                ]
            },
            "Action": [
                "sts:AssumeRole"
            ]
        }
    ]
  }
`
	ebsCsiTrust = `{
    "Version": "2012-10-17",
    "Statement": [
        {
            "Effect": "Allow",
            "Principal": {
                "Service": "pods.eks.amazonaws.com"
            },
            "Action": [
                "sts:AssumeRole",
                "sts:TagSession"
            ]
        }
    ]
}
`
)

func roleControlPlane() iamv1beta1.Role {
	return role("controlplaneRole", "controlplane", controlPlaneTrust, "arn:aws:iam::aws:policy/AmazonEKSClusterPolicy")
}

func roleNodeGroup() iamv1beta1.Role {
	return role("nodegroupRole", "nodegroup", nodeGroupTrust,
		"arn:aws:iam::aws:policy/AmazonEKSWorkerNodePolicy",
		"arn:aws:iam::aws:policy/AmazonEKS_CNI_Policy",
		"arn:aws:iam::aws:policy/service-role/AmazonEBSCSIDriverPolicy",
		"arn:aws:iam::aws:policy/AmazonEC2ContainerRegistryReadOnly",
	)
}

func roleEbsCsiDriver() iamv1beta1.Role {
	return role("ebsCSIDriverRole", "ebs-csi-driver", ebsCsiTrust, "arn:aws:iam::aws:policy/service-role/AmazonEBSCSIDriverPolicy")
}

func securityGroup(m *metav1.ObjectMeta, forProvider *ec2v1beta1.SecurityGroupSpecForProvider) ec2v1beta1.SecurityGroup {
	kind, name := defaultRef()
	return ec2v1beta1.SecurityGroup{
		APIVersion: ptr.To(ec2v1beta1.SecurityGroupAPIVersionec2AwsMUpboundIoV1Beta1),
		Kind:       ptr.To(ec2v1beta1.SecurityGroupKindSecurityGroup),
		Metadata:   m,
		Spec: &ec2v1beta1.SecurityGroupSpec{
			ForProvider:        forProvider,
			ManagementPolicies: &[]ec2v1beta1.SecurityGroupSpecManagementPoliciesItem{"*"},
			ProviderConfigRef:  &ec2v1beta1.SecurityGroupSpecProviderConfigRef{Kind: &kind, Name: &name},
		},
	}
}

// ---------------------------------------------------------------------------------------------------------------------
// The ProviderConfigs of the new cluster

func kubeconfigSecret() (key, name, ns string) {
	return "kubeconfig", xrName + "-ekscluster", namespace
}

func providerConfigHelm() helmv1beta1.ProviderConfig {
	key, name, ns := kubeconfigSecret()
	return helmv1beta1.ProviderConfig{
		APIVersion: ptr.To(helmv1beta1.ProviderConfigAPIVersionhelmMCrossplaneIoV1Beta1),
		Kind:       ptr.To(helmv1beta1.ProviderConfigKindProviderConfig),
		Metadata:   providerConfigMeta("providerConfig-helm"),
		Spec: &helmv1beta1.ProviderConfigSpec{
			Credentials: &helmv1beta1.ProviderConfigSpecCredentials{
				SecretRef: &helmv1beta1.ProviderConfigSpecCredentialsSecretRef{Key: &key, Name: &name, Namespace: &ns},
				Source:    ptr.To(helmv1beta1.ProviderConfigSpecCredentialsSourceSecret),
			},
		},
	}
}

func providerConfigKubernetes() k8sv1alpha1.ProviderConfig {
	key, name, ns := kubeconfigSecret()
	return k8sv1alpha1.ProviderConfig{
		APIVersion: ptr.To(k8sv1alpha1.ProviderConfigAPIVersionkubernetesMCrossplaneIoV1Alpha1),
		Kind:       ptr.To(k8sv1alpha1.ProviderConfigKindProviderConfig),
		Metadata:   providerConfigMeta("providerConfig-kubernetes"),
		Spec: &k8sv1alpha1.ProviderConfigSpec{
			Credentials: &k8sv1alpha1.ProviderConfigSpecCredentials{
				SecretRef: &k8sv1alpha1.ProviderConfigSpecCredentialsSecretRef{Key: &key, Name: &name, Namespace: &ns},
				Source:    ptr.To(k8sv1alpha1.ProviderConfigSpecCredentialsSourceSecret),
			},
		},
	}
}

func providerConfigMeta(resourceName string) *metav1.ObjectMeta {
	m := meta(resourceName, nil)
	m.Name = ptr.To(xrName)
	return m
}
