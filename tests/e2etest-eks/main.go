// Package main generates the E2ETest for the EKS composition: apply an EKS next to the Network it runs in, wait for
// both to be Ready, delete everything. The ProviderConfig authenticates by web identity; the output holds no secret.
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"k8s.io/utils/ptr"
	"sigs.k8s.io/yaml"

	metav1 "dev.upbound.io/models/io/k8s/meta/v1"
	metav1alpha1 "dev.upbound.io/models/io/upbound/dev/meta/v1alpha1"
	awsv1beta1 "dev.upbound.io/models/io/upbound/m/aws/v1beta1"
	platformawsv1alpha1 "dev.upbound.io/models/io/upbound/platform/aws/v1alpha1"
)

const (
	// The XR names and the region are the identity of the test's cloud resources: the cloud sweeper's fixtures
	// derive their patterns from them.
	xrName    = "configuration-aws-eks"
	namespace = "default"
	region    = "us-west-2"
)

func main() {
	manifests := resourcesToItems[metav1alpha1.E2ETestSpecManifestsItem](
		eks(),
		network(),
	)
	extraResources := resourcesToItems[metav1alpha1.E2ETestSpecExtraResourcesItem](
		providerConfig(),
	)
	test := metav1alpha1.E2ETest{
		APIVersion: ptr.To(metav1alpha1.E2ETestAPIVersionmetaDevUpboundIoV1Alpha1),
		Kind:       ptr.To(metav1alpha1.E2ETestKindE2ETest),
		Metadata:   &metav1.ObjectMeta{Name: ptr.To("eks")},
		Spec: &metav1alpha1.E2ETestSpec{
			Crossplane: &metav1alpha1.E2ETestSpecCrossplane{
				AutoUpgrade: &metav1alpha1.E2ETestSpecCrossplaneAutoUpgrade{
					Channel: ptr.To(metav1alpha1.E2ETestSpecCrossplaneAutoUpgradeChannelNone),
				},
				State:   ptr.To(metav1alpha1.E2ETestSpecCrossplaneStateRunning),
				Version: ptr.To("2.5.0-up.2"),
			},
			CleanupTimeoutSeconds: ptr.To(600),
			SetupTimeoutSeconds:   ptr.To(600),
			DefaultConditions:     &[]string{"Ready"},
			Manifests:             &manifests,
			ExtraResources:        &extraResources,
			SkipDelete:            ptr.To(false),
			TimeoutSeconds:        ptr.To(4500),
		},
	}
	out, err := yaml.Marshal(map[string]any{"items": []any{test}})
	if err != nil {
		fmt.Fprintf(os.Stderr, "encoding YAML: %v\n", err)
		os.Exit(1)
	}
	fmt.Print(string(out))
}

// eks is the cluster under test, with the parameters of the XRD's defaults spelled out.
func eks() platformawsv1alpha1.EKS {
	return platformawsv1alpha1.EKS{
		APIVersion: ptr.To(platformawsv1alpha1.EKSApiVersionawsPlatformUpboundIoV1Alpha1),
		Kind:       ptr.To(platformawsv1alpha1.EKSKindEKS),
		Metadata:   &metav1.ObjectMeta{Name: ptr.To(xrName), Namespace: ptr.To(namespace)},
		Spec: &platformawsv1alpha1.EKSSpec{
			Parameters: &platformawsv1alpha1.EKSSpecParameters{
				ID:     ptr.To(xrName),
				Region: ptr.To(region),
				AccessConfig: &platformawsv1alpha1.EKSSpecParametersAccessConfig{
					AuthenticationMode:                      ptr.To(platformawsv1alpha1.EKSSpecParametersAccessConfigAuthenticationModeCONFIGMAP),
					BootstrapClusterCreatorAdminPermissions: ptr.To(true),
				},
				Naming: ptr.To(platformawsv1alpha1.EKSSpecParametersNamingGenerated),
				Nodes: &platformawsv1alpha1.EKSSpecParametersNodes{
					Count:        ptr.To(1),
					InstanceType: ptr.To("t3.small"),
				},
				ProviderConfigName: ptr.To("default"),
				Version:            ptr.To(platformawsv1alpha1.EKSSpecParametersVersion134),
			},
		},
	}
}

// network is the VPC the cluster's subnets are selected from.
func network() platformawsv1alpha1.Network {
	subnet := func(az, cidr string, kind platformawsv1alpha1.NetworkSpecParametersSubnetsItemType) platformawsv1alpha1.NetworkSpecParametersSubnetsItem {
		return platformawsv1alpha1.NetworkSpecParametersSubnetsItem{
			AvailabilityZone: ptr.To(az),
			CidrBlock:        ptr.To(cidr),
			Type:             ptr.To(kind),
		}
	}
	return platformawsv1alpha1.Network{
		APIVersion: ptr.To(platformawsv1alpha1.NetworkAPIVersionawsPlatformUpboundIoV1Alpha1),
		Kind:       ptr.To(platformawsv1alpha1.NetworkKindNetwork),
		Metadata:   &metav1.ObjectMeta{Name: ptr.To(xrName), Namespace: ptr.To(namespace)},
		Spec: &platformawsv1alpha1.NetworkSpec{
			Parameters: &platformawsv1alpha1.NetworkSpecParameters{
				ID:                 ptr.To(xrName),
				Region:             ptr.To(region),
				ManagementPolicies: &[]platformawsv1alpha1.NetworkSpecParametersManagementPoliciesItem{"*"},
				ProviderConfigName: ptr.To("default"),
				VpcCidrBlock:       ptr.To("192.168.0.0/16"),
				Subnets: &[]platformawsv1alpha1.NetworkSpecParametersSubnetsItem{
					subnet(region+"a", "192.168.0.0/18", "public"),
					subnet(region+"b", "192.168.64.0/18", "public"),
					subnet(region+"a", "192.168.128.0/18", "private"),
					subnet(region+"b", "192.168.192.0/18", "private"),
				},
			},
		},
	}
}

// providerConfig authenticates the providers with the e2e role, by web identity.
func providerConfig() awsv1beta1.ProviderConfig {
	return awsv1beta1.ProviderConfig{
		APIVersion: ptr.To(awsv1beta1.ProviderConfigAPIVersionawsMUpboundIoV1Beta1),
		Kind:       ptr.To(awsv1beta1.ProviderConfigKindProviderConfig),
		Metadata:   &metav1.ObjectMeta{Name: ptr.To("default"), Namespace: ptr.To(namespace)},
		Spec: &awsv1beta1.ProviderConfigSpec{
			Credentials: &awsv1beta1.ProviderConfigSpecCredentials{
				Source: ptr.To(awsv1beta1.ProviderConfigSpecCredentialsSourceUpbound),
				Upbound: &awsv1beta1.ProviderConfigSpecCredentialsUpbound{
					WebIdentity: &awsv1beta1.ProviderConfigSpecCredentialsUpboundWebIdentity{
						RoleARN: ptr.To("arn:aws:iam::609897127049:role/solutions-e2e-provider-aws"),
					},
				},
			},
		},
	}
}

func resourcesToItems[T any](resources ...any) []T {
	items := make([]T, 0, len(resources))
	for _, r := range resources {
		var item T
		bs, err := json.Marshal(r)
		if err == nil {
			err = json.Unmarshal(bs, &item)
		}
		if err != nil {
			panic(fmt.Sprintf("converting item: %v", err))
		}
		items = append(items, item)
	}
	return items
}
