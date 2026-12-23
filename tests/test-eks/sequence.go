package main

// The order the resources are composed in. Each test adds the resources that become composable once the previous ones
// are observed and Ready, and asserts everything composed so far.
//
// Sequence 0 (composed immediately): the cluster, the IAM roles (control plane, node group, EBS CSI driver) and the
// ProviderConfigs.
// Sequence 1 (the cluster is Ready): the cluster auth and the EBS CSI driver's pod identity association: AWS refuses
// an association for a cluster it doesn't have yet. The render suite shows that it is not composed before.
// Sequence 2 (the cluster auth is Ready): the vpc-cni add-on.
// Sequence 3 (the vpc-cni add-on is Ready): the node group.
// Sequence 4 (the pod identity association and the node group are Ready): the EBS CSI driver and pod identity agent
// add-ons.

import (
	"fmt"

	metav1alpha1 "dev.upbound.io/models/io/upbound/dev/meta/v1alpha1"
)

const (
	eksAPI = "eks.aws.m.upbound.io/v1beta1"
	iamAPI = "iam.aws.m.upbound.io/v1beta1"
)

func sequenceTests() []metav1alpha1.CompositionTest {
	const xrPath = "examples/eks/eks-xr.yaml"

	ready := func(atProvider map[string]any) map[string]any {
		return map[string]any{"atProvider": atProvider, "conditions": readyConditions()}
	}

	// What each step observes. The names are the ones the control plane gave the resources.
	observedCluster := func() any {
		return observed(seqCluster(), "configuration-aws-eks-cluster", ready(map[string]any{"id": "test-kubernetes-cluster"}))
	}
	observedClusterAuth := func() any {
		return observed(seqClusterAuth(), "configuration-aws-eks-clusterauth", ready(map[string]any{"lastRefreshTime": "12345"}))
	}
	observedVpcCni := func() any {
		return observed(vpcCniAddon(), "configuration-aws-eks-vpccni", ready(map[string]any{"id": "test-vpc-cni-addon"}))
	}
	observedEbsRole := func() any {
		return observed(roleEbsCsiDriver(), "configuration-aws-eks-ebscsidriverrole",
			ready(map[string]any{"arn": "arn:aws:iam::123456789012:role/test-ebs-csi-driver-role"}))
	}
	observedAssociation := func() any {
		return observed(ebsCsiPodIdentityAssociation(), "configuration-aws-eks-ebscsipodidentity",
			ready(map[string]any{"associationId": "test-pod-identity-association"}))
	}
	observedNodeGroup := func() any {
		return observed(nodeGroupPublic(), "configuration-aws-eks-nodegrouppublic", ready(map[string]any{"id": "test-nodegroup-public"}))
	}
	observedAgentAddon := func() any {
		return observed(podIdentityAgentAddon(), "configuration-aws-eks-podidentityagent",
			ready(map[string]any{"id": "test-eks-pod-identity-agent-addon"}))
	}
	observedEbsAddon := func() any {
		return observed(ebsCsiDriverAddon(), "configuration-aws-eks-ebscsi", ready(map[string]any{"id": "test-ebs-csi-addon"}))
	}

	seq0 := func() []any {
		return []any{
			xr(), seqCluster(), roleControlPlane(), roleNodeGroup(), roleEbsCsiDriver(),
			providerConfigHelm(), providerConfigKubernetes(),
		}
	}
	seq1 := func() []any { return append(seq0(), seqClusterAuth(), ebsCsiPodIdentityAssociation()) }
	seq2 := func() []any { return append(seq1(), vpcCniAddon()) }
	seq3 := func() []any { return append(seq2(), nodeGroupPublic()) }
	seq4 := func() []any { return append(seq3(), ebsCsiDriverAddon(), podIdentityAgentAddon()) }

	obs1 := func() []any { return []any{observedCluster()} }
	obs2 := func() []any { return append(obs1(), observedClusterAuth()) }
	obs3 := func() []any { return append(obs2(), observedVpcCni()) }
	obs4 := func() []any { return append(obs3(), observedEbsRole(), observedAssociation(), observedNodeGroup()) }

	cases := []testCase{
		{name: "sequence-0", xrPath: xrPath, asserts: seq0()},
		{name: "sequence-0-cluster-ready", xrPath: xrPath, observed: obs1(), asserts: seq1()},
		{name: "sequence-0-cluster-auth-ready", xrPath: xrPath, observed: obs2(), asserts: seq2()},
		{name: "sequence-0-vpc-cni-addon-ready", xrPath: xrPath, observed: obs3(), asserts: seq3()},
		{name: "sequence-0-pod-identity-and-nodegroup-ready", xrPath: xrPath, observed: obs4(), asserts: seq4()},
		// An existing add-on must keep being composed before the node group is ready, or adoption drops it and
		// Crossplane creates a duplicate.
		{
			name:     "pod-identity-agent-addon-survives-unready-nodegroup",
			xrPath:   xrPath,
			observed: []any{observedAgentAddon()},
			asserts:  []any{podIdentityAgentAddon()},
		},
		// Deletion ordering: once the ProviderConfigs and the cluster resources exist, the cluster, its kubeconfig
		// (ClusterAuth), the node group and the EBS CSI driver are each guarded by both ProviderConfigs, so in-cluster
		// Releases and Objects are deleted first.
		{
			name:   "deletion-ordering-usages",
			xrPath: xrPath,
			observed: append(obs4(),
				observed(providerConfigHelm(), xrName, nil),
				observed(providerConfigKubernetes(), xrName, nil),
				observedEbsAddon(),
				observedAgentAddon(),
			),
			asserts: usages(),
		},
	}
	return build(cases, 60)
}

// usages is every Usage the function composes: each of the used resources is kept by both ProviderConfigs. The whole
// spec is asserted, so no field can go missing unnoticed.
func usages() []any {
	used := []struct{ name, apiVersion, kind, resName string }{
		{"configuration-aws-eks-cluster", eksAPI, "Cluster", "kubernetesCluster"},
		{"configuration-aws-eks-clusterauth", eksAPI, "ClusterAuth", "kubernetesClusterAuth"},
		{"configuration-aws-eks-nodegrouppublic", eksAPI, "NodeGroup", "nodeGroupPublic"},
		// The EBS CSI driver deletes the volumes of deleted PersistentVolumes.
		{"configuration-aws-eks-ebscsi", eksAPI, "Addon", "aws-ebs-csi-driver-addon"},
		{"configuration-aws-eks-ebscsipodidentity", eksAPI, "PodIdentityAssociation", "ebsCSIDriverPodIdentityAssociation"},
		{"configuration-aws-eks-ebscsidriverrole", iamAPI, "Role", "ebsCSIDriverRole"},
		{"configuration-aws-eks-podidentityagent", eksAPI, "Addon", "eks-pod-identity-agent-addon"},
	}
	users := []struct{ resName, apiVersion string }{
		{"providerConfig-helm", "helm.m.crossplane.io/v1beta1"},
		{"providerConfig-kubernetes", "kubernetes.m.crossplane.io/v1alpha1"},
	}
	var out []any
	for _, u := range used {
		for _, by := range users {
			out = append(out, map[string]any{
				"apiVersion": "protection.crossplane.io/v1beta1",
				"kind":       "Usage",
				"metadata": map[string]any{"annotations": map[string]any{
					resourceNameAnnotation: fmt.Sprintf("usage-%s-by-%s", u.resName, by.resName),
				}},
				"spec": map[string]any{
					"replayDeletion": true,
					"reason":         fmt.Sprintf("%s must stay until every in-cluster resource using %s is deleted", u.resName, by.resName),
					"of": map[string]any{
						"apiVersion":  u.apiVersion,
						"kind":        u.kind,
						"resourceRef": map[string]any{"name": u.name},
					},
					"by": map[string]any{
						"apiVersion":  by.apiVersion,
						"kind":        "ProviderConfig",
						"resourceRef": map[string]any{"name": xrName},
					},
				},
			})
		}
	}
	return out
}
