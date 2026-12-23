package main

import (
	"crypto/sha256"
	"encoding/hex"

	"github.com/crossplane/function-sdk-go/resource"
)

// The composition resource names. Renaming one deletes the live resource and
// creates another.
const (
	keyControlPlaneRole         resource.Name = "controlplaneRole"
	keyCluster                  resource.Name = "kubernetesCluster"
	keyClusterSecurityGroup     resource.Name = "clusterSecurityGroupImport"
	keyClusterAuth              resource.Name = "kubernetesClusterAuth"
	keyNodeGroupRole            resource.Name = "nodegroupRole"
	keyNodeGroup                resource.Name = "nodeGroupPublic"
	keyVPCCNIAddon              resource.Name = "vpc-cni-addon"
	keyEBSCSIDriverRole         resource.Name = "ebsCSIDriverRole"
	keyEBSCSIDriverPodIdentity  resource.Name = "ebsCSIDriverPodIdentityAssociation"
	keyEBSCSIDriverAddon        resource.Name = "aws-ebs-csi-driver-addon"
	keyPodIdentityAgentAddon    resource.Name = "eks-pod-identity-agent-addon"
	keyProviderConfigKubernetes resource.Name = "providerConfig-kubernetes"
	keyProviderConfigHelm       resource.Name = "providerConfig-helm"
)

// The access names carry a digest of the principal, so that a changed
// principal replaces the resources: their principal can't be updated.
func keyAccessEntry(principalArn string) resource.Name {
	return digestName("accessEntry-" + principalArn)
}

func keyAccessPolicyAssociation(principalArn string) resource.Name {
	return digestName("accessPolicyAssociation-" + principalArn)
}

func digestName(s string) resource.Name {
	sum := sha256.Sum256([]byte(s))
	return resource.Name(hex.EncodeToString(sum[:]))
}

// externalNameKeys are the composition resource names that
// spec.parameters.externalNames may name.
func externalNameKeys(p *parameters) []resource.Name {
	keys := []resource.Name{
		keyControlPlaneRole,
		keyCluster,
		keyClusterSecurityGroup,
		keyClusterAuth,
		keyNodeGroupRole,
		keyNodeGroup,
		keyVPCCNIAddon,
		keyEBSCSIDriverRole,
		keyEBSCSIDriverPodIdentity,
		keyEBSCSIDriverAddon,
		keyPodIdentityAgentAddon,
		keyProviderConfigKubernetes,
		keyProviderConfigHelm,
	}
	if p.principalArn != "" {
		keys = append(keys, keyAccessEntry(p.principalArn), keyAccessPolicyAssociation(p.principalArn))
	}
	return keys
}
