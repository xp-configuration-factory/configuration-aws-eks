package main

import (
	"slices"
	"strings"

	"k8s.io/utils/ptr"

	"github.com/crossplane/function-sdk-go/errors"
	"github.com/crossplane/function-sdk-go/resource"

	metav1 "dev.upbound.io/models/io/k8s/meta/v1"
	platformawsv1alpha1 "dev.upbound.io/models/io/upbound/platform/aws/v1alpha1"
)

const (
	externalNameAnnotation = "crossplane.io/external-name"

	// networkIDLabel selects the subnets of the Network with the same id.
	networkIDLabel = "networks.aws.platform.upbound.io/network-id"
)

// parameters are the XR's spec.parameters, validated and defaulted.
type parameters struct {
	id                 string
	region             string
	version            *string
	deterministicNames bool
	providerConfigName string // empty: the provider's default
	managementPolicies []string
	externalNames      map[string]string

	authenticationMode           *string
	bootstrapClusterCreatorAdmin *bool
	principalArn                 string // empty: no admin access entry

	nodeCount    int
	instanceType string
}

func parseParameters(xr *platformawsv1alpha1.EKS) (*parameters, error) {
	var in platformawsv1alpha1.EKSSpecParameters
	if xr.Spec != nil && xr.Spec.Parameters != nil {
		in = *xr.Spec.Parameters
	}
	var missing []string
	if in.ID == nil {
		missing = append(missing, "spec.parameters.id")
	}
	if in.Region == nil {
		missing = append(missing, "spec.parameters.region")
	}
	if in.Nodes == nil || in.Nodes.Count == nil {
		missing = append(missing, "spec.parameters.nodes.count")
	}
	if in.Nodes == nil || in.Nodes.InstanceType == nil {
		missing = append(missing, "spec.parameters.nodes.instanceType")
	}
	if len(missing) > 0 {
		return nil, errors.Errorf("required but not set: %s", strings.Join(missing, ", "))
	}

	p := &parameters{
		id:                 *in.ID,
		region:             *in.Region,
		deterministicNames: ptr.Deref(in.Naming, "") == platformawsv1alpha1.EKSSpecParametersNamingDeterministic,
		providerConfigName: ptr.Deref(in.ProviderConfigName, ""),
		externalNames:      ptr.Deref(in.ExternalNames, nil),
		nodeCount:          *in.Nodes.Count,
		instanceType:       *in.Nodes.InstanceType,
	}
	if in.Version != nil {
		p.version = ptr.To(string(*in.Version))
	}
	for _, m := range ptr.Deref(in.ManagementPolicies, nil) {
		p.managementPolicies = append(p.managementPolicies, string(m))
	}
	if len(p.managementPolicies) == 0 {
		p.managementPolicies = []string{"*"}
	}
	if a := in.AccessConfig; a != nil {
		if a.AuthenticationMode != nil {
			p.authenticationMode = ptr.To(string(*a.AuthenticationMode))
		}
		p.bootstrapClusterCreatorAdmin = a.BootstrapClusterCreatorAdminPermissions
	}
	if in.Iam != nil {
		p.principalArn = ptr.Deref(in.Iam.PrincipalArn, "")
	}
	return p, p.validateExternalNames()
}

// validateExternalNames rejects a key that names no composed resource. Ignoring
// it would leave that resource unadopted and create a duplicate in AWS. The XRD
// can't enumerate the keys, since two of them depend on iam.principalArn.
func (p *parameters) validateExternalNames() error {
	valid := externalNameKeys(p)
	var unknown []string
	for k := range p.externalNames {
		if !slices.Contains(valid, resource.Name(k)) {
			unknown = append(unknown, k)
		}
	}
	if len(unknown) == 0 {
		return nil
	}
	slices.Sort(unknown)
	return errors.Errorf("spec.parameters.externalNames has unknown key(s) %v; valid keys for this EKS are %v", unknown, valid)
}

// metadata is the metadata of a composed resource: every resource that can be
// adopted takes its external name from here.
func (p *parameters) metadata(key resource.Name) *metav1.ObjectMeta {
	m := &metav1.ObjectMeta{}
	if name, ok := p.externalNames[string(key)]; ok {
		m.Annotations = &map[string]string{externalNameAnnotation: name}
	}
	return m
}

// namedMetadata also sets the name when spec.parameters.naming is
// Deterministic. The name of these resources is their identifier in AWS, so a
// known name lets a control plane without prior state adopt them. Without a
// name Crossplane generates one, and setting it on a live resource replaces it.
func (p *parameters) namedMetadata(key resource.Name, suffix string) *metav1.ObjectMeta {
	m := p.metadata(key)
	if p.deterministicNames {
		m.Name = ptr.To(p.id + "-" + suffix)
	}
	return m
}

// identityTags find a resource in AWS without prior state: which EKS XR it
// belongs to, and which composed resource it is.
func (p *parameters) identityTags(key resource.Name) *map[string]string {
	return &map[string]string{
		"upbound.io/ctp-id":       p.id,
		"upbound.io/ctp-resource": string(key),
	}
}

func (p *parameters) publicSubnetLabels() *map[string]string {
	return &map[string]string{networkIDLabel: p.id, "access": "public"}
}

// kubeconfigSecretName is the Secret the ClusterAuth writes the kubeconfig to.
func (p *parameters) kubeconfigSecretName() string { return p.id + "-ekscluster" }

// policies converts the management policies to a model's enum type.
func policies[T ~string](p *parameters) *[]T {
	out := make([]T, len(p.managementPolicies))
	for i, m := range p.managementPolicies {
		out[i] = T(m)
	}
	return &out
}

// providerConfigRef refers to the XR's ProviderConfig, in the type of the model
// it is used in.
func providerConfigRef[T ~struct {
	Kind *string `json:"kind,omitempty"`
	Name *string `json:"name,omitempty"`
}](p *parameters) *T {
	if p.providerConfigName == "" {
		return nil
	}
	return &T{Kind: ptr.To("ProviderConfig"), Name: ptr.To(p.providerConfigName)}
}
