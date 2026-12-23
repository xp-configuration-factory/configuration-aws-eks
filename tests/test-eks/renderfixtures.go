package main

// Shared fixtures of the render suite: the XR, the observed resources and the expectations. The suite pins what the
// function renders from the outside, so it works on the loose shapes of the test model rather than on typed resources:
// an expectation names only the fields it asserts, and an expression key such as "(length(resourceRefs))" is not a
// field at all.

import (
	"fmt"
	"strings"
)

type obj = map[string]any

const (
	rXRName    = "payments"
	rNS        = "team-a"
	rID        = "shop"
	rRegion    = "eu-central-1"
	rPrincipal = "arn:aws:iam::123456789012:role/admin"
	// The composition resource names the function derives from iam.principalArn.
	accessEntryKey  = "378cb738bc725e0593cd1d7d93631305eacc3435bf02961b9ee07a6f9c6bed4f"
	accessPolicyKey = "a7a214767b7c5b551ad0ad2452f1c1b63e7fb1960782f2c276100c902db45ae8"
	rSGID           = "sg-0123456789abcdef0"

	eksAPIGroup  = "eks.aws.m.upbound.io/v1beta1"
	iamAPIGroup  = "iam.aws.m.upbound.io/v1beta1"
	ec2APIGroup  = "ec2.aws.m.upbound.io/v1beta1"
	helmAPIGroup = "helm.m.crossplane.io/v1beta1"
	k8sAPIGroup  = "kubernetes.m.crossplane.io/v1alpha1"

	helmConfigKey = "providerConfig-helm"
	k8sConfigKey  = "providerConfig-kubernetes"
)

type resourceKind struct{ apiVersion, kind string }

// Every composition resource name the function can emit, with its type, in the order of the function's output.
var kindOrder = []string{
	"controlplaneRole",
	"kubernetesCluster",
	"clusterSecurityGroupImport",
	"kubernetesClusterAuth",
	"nodegroupRole",
	"nodeGroupPublic",
	"vpc-cni-addon",
	"ebsCSIDriverRole",
	"ebsCSIDriverPodIdentityAssociation",
	"aws-ebs-csi-driver-addon",
	"eks-pod-identity-agent-addon",
	k8sConfigKey,
	helmConfigKey,
	accessEntryKey,
	accessPolicyKey,
}

var kinds = map[string]resourceKind{
	"controlplaneRole":                   {iamAPIGroup, "Role"},
	"kubernetesCluster":                  {eksAPIGroup, "Cluster"},
	"clusterSecurityGroupImport":         {ec2APIGroup, "SecurityGroup"},
	"kubernetesClusterAuth":              {eksAPIGroup, "ClusterAuth"},
	"nodegroupRole":                      {iamAPIGroup, "Role"},
	"nodeGroupPublic":                    {eksAPIGroup, "NodeGroup"},
	"vpc-cni-addon":                      {eksAPIGroup, "Addon"},
	"ebsCSIDriverRole":                   {iamAPIGroup, "Role"},
	"ebsCSIDriverPodIdentityAssociation": {eksAPIGroup, "PodIdentityAssociation"},
	"aws-ebs-csi-driver-addon":           {eksAPIGroup, "Addon"},
	"eks-pod-identity-agent-addon":       {eksAPIGroup, "Addon"},
	k8sConfigKey:                         {k8sAPIGroup, "ProviderConfig"},
	helmConfigKey:                        {helmAPIGroup, "ProviderConfig"},
	accessEntryKey:                       {eksAPIGroup, "AccessEntry"},
	accessPolicyKey:                      {eksAPIGroup, "AccessPolicyAssociation"},
}

// allKeys is the 13 fixed names, then the two derived from iam.principalArn.
var allKeys = kindOrder

// usedKeys are the resources every Usage protects, usersKeys the ProviderConfigs that use them.
var (
	usedKeys = []string{
		"kubernetesCluster",
		"kubernetesClusterAuth",
		"nodeGroupPublic",
		"aws-ebs-csi-driver-addon",
		"ebsCSIDriverPodIdentityAssociation",
		"ebsCSIDriverRole",
		"eks-pod-identity-agent-addon",
	}
	usersKeys = []string{helmConfigKey, k8sConfigKey}
)

// merge is the union of objects: a key of a later object replaces the same key of an earlier one, as a whole.
func merge(objs ...obj) obj {
	out := obj{}
	for _, o := range objs {
		for k, v := range o {
			out[k] = v
		}
	}
	return out
}

func contains(list []string, s string) bool {
	for _, e := range list {
		if e == s {
			return true
		}
	}
	return false
}

func without(list []string, s string) []string {
	var out []string
	for _, e := range list {
		if e != s {
			out = append(out, e)
		}
	}
	return out
}

func concat(lists ...[]any) []any {
	var out []any
	for _, l := range lists {
		out = append(out, l...)
	}
	return out
}

// ---------------------------------------------------------------------------------------------------------------------
// The XR

// renderXR is the XR with the parameters the XRD requires, and the given ones on top.
func renderXR(parameters obj) obj {
	return obj{
		"apiVersion": "aws.platform.upbound.io/v1alpha1",
		"kind":       "EKS",
		"metadata":   obj{"name": rXRName, "namespace": rNS},
		"spec": obj{"parameters": merge(
			obj{"id": rID, "region": rRegion, "nodes": obj{"count": 3}},
			parameters,
		)},
	}
}

// ---------------------------------------------------------------------------------------------------------------------
// Observed resources. A variant is one way a resource is, or is not, ready.

func cond(typ, state string) obj {
	return obj{"type": typ, "status": state, "reason": "Observed", "lastTransitionTime": "2026-01-01T00:00:00Z"}
}

type variant struct {
	conditions []any
	atProvider bool
}

var variants = map[string]variant{
	// every condition True and status.atProvider present: ready
	"ready": {[]any{cond("Ready", "True"), cond("Synced", "True")}, true},
	// Ready is False
	"notReady": {[]any{cond("Ready", "False"), cond("Synced", "True")}, true},
	// a third condition is False: all must be True
	"notSynced": {[]any{cond("Ready", "True"), cond("Synced", "True"), cond("LastAsyncOperation", "False")}, true},
	// conditions all True, but no status.atProvider yet
	"noAtProvider": {[]any{cond("Ready", "True"), cond("Synced", "True")}, false},
	// status.atProvider present, no conditions at all
	"noConditions": {nil, true},
}

func mockName(key string) string { return "obs-" + strings.ToLower(key) }

// observeWith is a resource as the control plane has it: its status as the variant says, with atProvider holding atp
// (or an id, when atp is empty), under the name mockedName (or the mock name of the key).
func observeWith(key, st string, atp obj, mockedName string) obj {
	v := variants[st]
	name := mockedName
	if name == "" {
		name = mockName(key)
	}
	status := obj{}
	if len(v.conditions) > 0 {
		status["conditions"] = v.conditions
	}
	if v.atProvider {
		if len(atp) == 0 {
			atp = obj{"id": "observed-" + key}
		}
		status["atProvider"] = atp
	}
	return obj{
		"apiVersion": kinds[key].apiVersion,
		"kind":       kinds[key].kind,
		"metadata": obj{
			"name":        name,
			"namespace":   rNS,
			"annotations": obj{resourceNameAnnotation: key},
		},
		"status": status,
	}
}

func observeIn(key, st string) obj { return observeWith(key, st, nil, "") }

// observe is a ready resource.
func observe(key string) obj { return observeIn(key, "ready") }

func usageName(used, user string) string { return fmt.Sprintf("usage-%s-by-%s", used, user) }

// observeUsage is a Usage as an earlier reconcile left it.
func observeUsage(used, user string) obj {
	return obj{
		"apiVersion": "protection.crossplane.io/v1beta1",
		"kind":       "Usage",
		"metadata": obj{
			"name":        "obs-" + strings.ToLower(usageName(used, user)),
			"namespace":   rNS,
			"annotations": obj{resourceNameAnnotation: usageName(used, user)},
		},
		"spec": obj{"reason": "observed"},
	}
}

// observeUsers are the ProviderConfigs, which only need to exist: Usages read their names.
func observeUsers() []any {
	return []any{observeIn(helmConfigKey, "noConditions"), observeIn(k8sConfigKey, "noConditions")}
}

// ---------------------------------------------------------------------------------------------------------------------
// Expectations

var (
	// noExternalName asserts that the function set no external name.
	noExternalName = obj{`(annotations."crossplane.io/external-name" == null)`: true}
	// generated is a resource the function leaves unnamed: Crossplane names it after the XR.
	generated = obj{
		"generateName": rXRName + "-",
		fmt.Sprintf("(starts_with(name, '%s-'))", rXRName): true,
	}
)

// composed is the expectation on a composed resource: its identity, the extra metadata and the extra spec.
func composed(key string, extra ...obj) obj {
	var extraMeta, extraSpec obj
	if len(extra) > 0 {
		extraMeta = extra[0]
	}
	if len(extra) > 1 {
		extraSpec = extra[1]
	}
	out := obj{
		"apiVersion": kinds[key].apiVersion,
		"kind":       kinds[key].kind,
		"metadata":   composedMeta(key, extraMeta),
	}
	if len(extraSpec) > 0 {
		out["spec"] = extraSpec
	}
	return out
}

// composedMeta is the metadata of the expectation: the composition resource name always identifies the resource, the
// extra annotations come with it, and any other extra key is added.
func composedMeta(key string, extra obj) obj {
	out := merge(extra)
	annotations := obj{resourceNameAnnotation: key}
	if more, ok := extra["annotations"].(obj); ok {
		annotations = merge(more, annotations)
	}
	out["annotations"] = annotations
	return out
}

func withExternalName(name string) obj {
	return obj{"annotations": obj{externalNameAnnotation: name}}
}

// expectXr is the expectation on the XR itself, with extra expectations on spec.crossplane and status.
func expectXr(extra obj) obj {
	return merge(obj{
		"apiVersion": "aws.platform.upbound.io/v1alpha1",
		"kind":       "EKS",
		"metadata":   obj{"name": rXRName, "namespace": rNS},
	}, extra)
}

// refCount is the exact number of composed resources, and of Usages among them. The XR's resourceRefs is the one place
// a surplus resource, or a gate that closed, shows. A negative number leaves its count out.
func refCount(total, usages int) obj {
	c := obj{}
	if total >= 0 {
		c["(length(resourceRefs))"] = total
	}
	if usages >= 0 {
		c["(length(resourceRefs[?kind == 'Usage']))"] = usages
	}
	return obj{"spec": obj{"crossplane": c}}
}

func refs(total int) obj { return refCount(total, -1) }

// renderCase is one test of the render suite.
func renderCase(name string, parameters obj, observed []any, expected []any) testCase {
	return testCase{name: name, xr: renderXR(parameters), observed: observed, asserts: expected}
}
