package main

import (
	"context"
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/crossplane/function-sdk-go/logging"
	fnv1 "github.com/crossplane/function-sdk-go/proto/v1"
	"github.com/crossplane/function-sdk-go/resource"
)

const principal = "arn:aws:iam::123456789012:role/admin"

// kinds are the resources of an EKS XR with every option set.
var kinds = map[resource.Name][2]string{
	keyControlPlaneRole:                   {"iam.aws.m.upbound.io/v1beta1", "Role"},
	keyNodeGroupRole:                      {"iam.aws.m.upbound.io/v1beta1", "Role"},
	keyEBSCSIDriverRole:                   {"iam.aws.m.upbound.io/v1beta1", "Role"},
	keyCluster:                            {"eks.aws.m.upbound.io/v1beta1", "Cluster"},
	keyClusterAuth:                        {"eks.aws.m.upbound.io/v1beta1", "ClusterAuth"},
	keyNodeGroup:                          {"eks.aws.m.upbound.io/v1beta1", "NodeGroup"},
	keyVPCCNIAddon:                        {"eks.aws.m.upbound.io/v1beta1", "Addon"},
	keyEBSCSIDriverAddon:                  {"eks.aws.m.upbound.io/v1beta1", "Addon"},
	keyPodIdentityAgentAddon:              {"eks.aws.m.upbound.io/v1beta1", "Addon"},
	keyEBSCSIDriverPodIdentity:            {"eks.aws.m.upbound.io/v1beta1", "PodIdentityAssociation"},
	keyAccessEntry(principal):             {"eks.aws.m.upbound.io/v1beta1", "AccessEntry"},
	keyAccessPolicyAssociation(principal): {"eks.aws.m.upbound.io/v1beta1", "AccessPolicyAssociation"},
	keyClusterSecurityGroup:               {"ec2.aws.m.upbound.io/v1beta1", "SecurityGroup"},
	keyProviderConfigHelm:                 {"helm.m.crossplane.io/v1beta1", "ProviderConfig"},
	keyProviderConfigKubernetes:           {"kubernetes.m.crossplane.io/v1alpha1", "ProviderConfig"},
}

// immediate are composed on the first reconcile of a minimal XR.
var immediate = []resource.Name{
	keyControlPlaneRole, keyCluster, keyNodeGroupRole, keyEBSCSIDriverRole,
	keyProviderConfigHelm, keyProviderConfigKubernetes,
}

// protected are the resources that both ProviderConfigs keep until they are gone.
var protected = []resource.Name{
	keyCluster, keyClusterAuth, keyNodeGroup, keyEBSCSIDriverAddon, keyEBSCSIDriverPodIdentity, keyEBSCSIDriverRole,
	keyPodIdentityAgentAddon,
}

func usageKeys() []resource.Name {
	var keys []resource.Name
	for _, of := range protected {
		for _, by := range []resource.Name{keyProviderConfigHelm, keyProviderConfigKubernetes} {
			keys = append(keys, "usage-"+of+"-by-"+by)
		}
	}
	return keys
}

func mustStruct(t *testing.T, v any) *fnv1.Resource {
	t.Helper()
	bs, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return &fnv1.Resource{Resource: resource.MustStructJSON(string(bs))}
}

func xr(t *testing.T, parameters map[string]any) *fnv1.Resource {
	t.Helper()
	p := map[string]any{"id": "shop", "region": "eu-central-1", "nodes": map[string]any{"count": 3, "instanceType": "m5.large"}}
	maps.Copy(p, parameters)
	return mustStruct(t, map[string]any{
		"apiVersion": "aws.platform.upbound.io/v1alpha1",
		"kind":       "EKS",
		"metadata":   map[string]any{"name": "payments", "namespace": "team-a"},
		"spec":       map[string]any{"parameters": p},
	})
}

func observed(t *testing.T, name resource.Name, ready bool) *fnv1.Resource {
	t.Helper()
	status := "False"
	if ready {
		status = "True"
	}
	atProvider := map[string]any{"id": "x"}
	if name == keyCluster {
		atProvider["vpcConfig"] = map[string]any{"clusterSecurityGroupId": "sg-1"}
	}
	return mustStruct(t, map[string]any{
		"apiVersion": kinds[name][0],
		"kind":       kinds[name][1],
		"metadata":   map[string]any{"name": "observed-" + strings.ToLower(string(name))},
		"status": map[string]any{
			"atProvider": atProvider,
			"conditions": []any{map[string]any{"type": "Ready", "status": status}, map[string]any{"type": "Synced", "status": "True"}},
		},
	})
}

func readyResources(t *testing.T, names ...resource.Name) map[string]*fnv1.Resource {
	t.Helper()
	out := map[string]*fnv1.Resource{}
	for _, n := range names {
		out[string(n)] = observed(t, n, true)
	}
	return out
}

func run(t *testing.T, req *fnv1.RunFunctionRequest) *fnv1.RunFunctionResponse {
	t.Helper()
	rsp, err := (&Function{log: logging.NewNopLogger()}).RunFunction(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	return rsp
}

func fatals(rsp *fnv1.RunFunctionResponse) []string {
	var msgs []string
	for _, r := range rsp.GetResults() {
		if r.GetSeverity() == fnv1.Severity_SEVERITY_FATAL {
			msgs = append(msgs, r.GetMessage())
		}
	}
	return msgs
}

// composedNames runs the function and returns the names it composed, sorted.
func composedNames(t *testing.T, parameters map[string]any, resources map[string]*fnv1.Resource) []string {
	t.Helper()
	rsp := run(t, &fnv1.RunFunctionRequest{Observed: &fnv1.State{Composite: xr(t, parameters), Resources: resources}})
	if f := fatals(rsp); len(f) != 0 {
		t.Fatalf("fatal results: %q", f)
	}
	return slices.Sorted(maps.Keys(rsp.GetDesired().GetResources()))
}

func sorted(names ...resource.Name) []string {
	out := make([]string, len(names))
	for i, n := range names {
		out[i] = string(n)
	}
	slices.Sort(out)
	return out
}

func with(names []resource.Name, more ...resource.Name) []resource.Name {
	return append(slices.Clone(names), more...)
}

func TestCreationOrder(t *testing.T) {
	cases := map[string]struct {
		ready []resource.Name
		want  []resource.Name
	}{
		"Nothing": {nil, immediate},
		// Every resource that names the cluster waits for it to be ready: AWS has no such cluster before.
		"Cluster":     {[]resource.Name{keyCluster}, with(immediate, keyClusterAuth, keyClusterSecurityGroup, keyEBSCSIDriverPodIdentity)},
		"ClusterAuth": {[]resource.Name{keyClusterAuth}, with(immediate, keyClusterAuth, keyVPCCNIAddon)},
		"VPCCNI":      {[]resource.Name{keyVPCCNIAddon}, with(immediate, keyVPCCNIAddon, keyNodeGroup)},
		"NodeGroup":   {[]resource.Name{keyNodeGroup}, with(immediate, keyNodeGroup, keyPodIdentityAgentAddon)},
		// The association exists already, so it stays while the cluster is not ready.
		"PodIdentity": {[]resource.Name{keyEBSCSIDriverPodIdentity}, with(immediate, keyEBSCSIDriverPodIdentity)},
		"NodeGroupAndPodIdentity": {
			[]resource.Name{keyNodeGroup, keyEBSCSIDriverPodIdentity},
			with(immediate, keyNodeGroup, keyPodIdentityAgentAddon, keyEBSCSIDriverAddon, keyEBSCSIDriverPodIdentity),
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if diff := cmp.Diff(sorted(tc.want...), composedNames(t, nil, readyResources(t, tc.ready...))); diff != "" {
				t.Errorf("composed resources (-want +got):\n%s", diff)
			}
		})
	}
}

// The access entry and its policy association name the cluster, and the policy
// is associated with the entry: each waits for what it needs.
func TestAccessWaitsForTheClusterAndTheEntry(t *testing.T) {
	parameters := map[string]any{"iam": map[string]any{"principalArn": principal}}
	entry, policy := keyAccessEntry(principal), keyAccessPolicyAssociation(principal)
	cases := map[string]struct {
		observed map[string]*fnv1.Resource
		want     []resource.Name
	}{
		"Nothing":         {nil, immediate},
		"ClusterNotReady": {map[string]*fnv1.Resource{string(keyCluster): observed(t, keyCluster, false)}, with(immediate, keyClusterSecurityGroup)},
		"ClusterReady":    {readyResources(t, keyCluster), with(immediate, keyClusterAuth, keyClusterSecurityGroup, keyEBSCSIDriverPodIdentity, entry)},
		"EntryNotReady": {
			map[string]*fnv1.Resource{string(keyCluster): observed(t, keyCluster, true), string(entry): observed(t, entry, false)},
			with(immediate, keyClusterAuth, keyClusterSecurityGroup, keyEBSCSIDriverPodIdentity, entry),
		},
		"EntryReady": {
			readyResources(t, keyCluster, entry),
			with(immediate, keyClusterAuth, keyClusterSecurityGroup, keyEBSCSIDriverPodIdentity, entry, policy),
		},
		// The entry exists, so it stays while the cluster is not ready.
		"EntryExistsClusterNotReady": {
			map[string]*fnv1.Resource{string(keyCluster): observed(t, keyCluster, false), string(entry): observed(t, entry, false)},
			with(immediate, keyClusterSecurityGroup, entry),
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if diff := cmp.Diff(sorted(tc.want...), composedNames(t, parameters, tc.observed)); diff != "" {
				t.Errorf("composed resources (-want +got):\n%s", diff)
			}
		})
	}
}

// A resource that exists is never dropped because another one is unready:
// Crossplane would delete it.
func TestExistingResourcesStay(t *testing.T) {
	everything := func(t *testing.T) map[string]*fnv1.Resource {
		t.Helper()
		all := readyResources(t, slices.Collect(maps.Keys(kinds))...)
		for _, u := range usageKeys() {
			all[string(u)] = mustStruct(t, map[string]any{"apiVersion": "protection.crossplane.io/v1beta1", "kind": "Usage", "metadata": map[string]any{"name": string(u)}})
		}
		return all
	}
	parameters := map[string]any{"iam": map[string]any{"principalArn": principal}}
	want := slices.Sorted(maps.Keys(everything(t)))

	for name := range kinds {
		t.Run(string(name), func(t *testing.T) {
			all := everything(t)
			all[string(name)] = observed(t, name, false)
			if diff := cmp.Diff(want, composedNames(t, parameters, all)); diff != "" {
				t.Errorf("composed resources while %s is unready (-want +got):\n%s", name, diff)
			}
		})
	}
	t.Run("Everything", func(t *testing.T) {
		all := everything(t)
		for name := range kinds {
			all[string(name)] = observed(t, name, false)
		}
		if diff := cmp.Diff(want, composedNames(t, parameters, all)); diff != "" {
			t.Errorf("composed resources while everything is unready (-want +got):\n%s", diff)
		}
	})
}

// The security group is adopted by the id the cluster reports, so it is
// composed only while the cluster reports one, also once it exists.
func TestClusterSecurityGroupFollowsTheReportedID(t *testing.T) {
	for name, reports := range map[string]bool{"Reported": true, "NotReported": false} {
		t.Run(name, func(t *testing.T) {
			resources := readyResources(t, keyCluster, keyClusterSecurityGroup)
			if !reports {
				resources[string(keyCluster)] = mustStruct(t, map[string]any{
					"apiVersion": kinds[keyCluster][0],
					"kind":       kinds[keyCluster][1],
					"metadata":   map[string]any{"name": "observed-kubernetescluster"},
					"status":     map[string]any{"atProvider": map[string]any{"vpcConfig": map[string]any{}}, "conditions": []any{map[string]any{"type": "Ready", "status": "True"}}},
				})
			}
			got := slices.Contains(composedNames(t, nil, resources), string(keyClusterSecurityGroup))
			if got != reports {
				t.Errorf("composed: want %v, got %v", reports, got)
			}
		})
	}
}

func TestUsages(t *testing.T) {
	all := slices.Collect(maps.Keys(kinds))
	usagesOf := func(names []string) []string {
		return slices.DeleteFunc(names, func(n string) bool { return !strings.HasPrefix(n, "usage-") })
	}

	t.Run("OnePerPair", func(t *testing.T) {
		if diff := cmp.Diff(sorted(usageKeys()...), usagesOf(composedNames(t, nil, readyResources(t, all...)))); diff != "" {
			t.Errorf("usages (-want +got):\n%s", diff)
		}
	})
	t.Run("WaitForTheUsedResource", func(t *testing.T) {
		resources := readyResources(t, all...)
		resources[string(keyCluster)] = observed(t, keyCluster, false)
		want := slices.DeleteFunc(sorted(usageKeys()...), func(n string) bool { return strings.HasPrefix(n, "usage-"+string(keyCluster)+"-") })
		if diff := cmp.Diff(want, usagesOf(composedNames(t, nil, resources))); diff != "" {
			t.Errorf("usages while the cluster is created (-want +got):\n%s", diff)
		}
	})
	t.Run("WaitForTheUsingResource", func(t *testing.T) {
		resources := readyResources(t, all...)
		delete(resources, string(keyProviderConfigHelm))
		want := slices.DeleteFunc(sorted(usageKeys()...), func(n string) bool { return strings.HasSuffix(n, string(keyProviderConfigHelm)) })
		if diff := cmp.Diff(want, usagesOf(composedNames(t, nil, resources))); diff != "" {
			t.Errorf("usages without the Helm ProviderConfig (-want +got):\n%s", diff)
		}
	})
	t.Run("Spec", func(t *testing.T) {
		rsp := run(t, &fnv1.RunFunctionRequest{Observed: &fnv1.State{Composite: xr(t, nil), Resources: readyResources(t, keyEBSCSIDriverRole, keyProviderConfigKubernetes)}})
		got := rsp.GetDesired().GetResources()["usage-ebsCSIDriverRole-by-providerConfig-kubernetes"].GetResource().AsMap()
		want := map[string]any{
			"apiVersion": "protection.crossplane.io/v1beta1",
			"kind":       "Usage",
			"spec": map[string]any{
				"replayDeletion": true,
				"reason":         "ebsCSIDriverRole must stay until every in-cluster resource using providerConfig-kubernetes is deleted",
				"of":             map[string]any{"apiVersion": "iam.aws.m.upbound.io/v1beta1", "kind": "Role", "resourceRef": map[string]any{"name": "observed-ebscsidriverrole"}},
				"by":             map[string]any{"apiVersion": "kubernetes.m.crossplane.io/v1alpha1", "kind": "ProviderConfig", "resourceRef": map[string]any{"name": "observed-providerconfig-kubernetes"}},
			},
		}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("usage (-want +got):\n%s", diff)
		}
	})
}

// compose rejects a name that two components build. No default component does,
// and together they build every resource.
func TestComponentsDoNotOverlap(t *testing.T) {
	in, err := newInput(&fnv1.RunFunctionRequest{Observed: &fnv1.State{
		Composite: xr(t, map[string]any{"iam": map[string]any{"principalArn": principal}}),
		Resources: readyResources(t, slices.Collect(maps.Keys(kinds))...),
	}})
	if err != nil {
		t.Fatal(err)
	}
	owner := map[resource.Name]component{}
	for _, c := range defaultComponents() {
		b, err := c.Build(in)
		if err != nil {
			t.Fatal(err)
		}
		for name := range b.resources {
			if o, ok := owner[name]; ok {
				t.Errorf("%s is composed by %T and %T", name, o, c)
			}
			owner[name] = c
		}
	}
	if diff := cmp.Diff(sorted(slices.Collect(maps.Keys(kinds))...), sorted(slices.Collect(maps.Keys(owner))...)); diff != "" {
		t.Errorf("composed by the components (-want +got):\n%s", diff)
	}
}

func TestExternalNames(t *testing.T) {
	names := map[string]any{}
	for name := range kinds {
		names[string(name)] = "adopt-" + string(name)
	}
	rsp := run(t, &fnv1.RunFunctionRequest{Observed: &fnv1.State{
		Composite: xr(t, map[string]any{"externalNames": names, "iam": map[string]any{"principalArn": principal}}),
		Resources: readyResources(t, slices.Collect(maps.Keys(kinds))...),
	}})
	if f := fatals(rsp); len(f) != 0 {
		t.Fatalf("fatal results: %q", f)
	}
	for name := range kinds {
		want := "adopt-" + string(name)
		if name == keyClusterSecurityGroup {
			want = "sg-1" // always the group the cluster reports
		}
		metadata, _ := rsp.GetDesired().GetResources()[string(name)].GetResource().AsMap()["metadata"].(map[string]any)
		annotations, _ := metadata["annotations"].(map[string]any)
		if annotations[externalNameAnnotation] != want {
			t.Errorf("%s: external name: want %q, got %v", name, want, annotations[externalNameAnnotation])
		}
	}
}

// A closed gate says what it waits for, until nothing waits any more.
func TestGateMessages(t *testing.T) {
	entry, policy := string(keyAccessEntry(principal)), string(keyAccessPolicyAssociation(principal))
	var (
		securityGroup    = "clusterSecurityGroupImport is composed once kubernetesCluster reports its security group id"
		clusterAuth      = "kubernetesClusterAuth is composed once kubernetesCluster is ready"
		nodeGroup        = "nodeGroupPublic is composed once vpc-cni-addon is ready"
		accessEntry      = entry + " is composed once kubernetesCluster is ready"
		accessPolicy     = policy + " is composed once kubernetesCluster and " + entry + " is ready"
		vpcCNI           = "vpc-cni-addon is composed once kubernetesClusterAuth is ready"
		podIdentityAgent = "eks-pod-identity-agent-addon is composed once nodeGroupPublic is ready"
		podIdentity      = "ebsCSIDriverPodIdentityAssociation is composed once kubernetesCluster is ready"
		ebsCSIDriver     = "aws-ebs-csi-driver-addon is composed once ebsCSIDriverPodIdentityAssociation and nodeGroupPublic is ready"
	)
	admin := map[string]any{"iam": map[string]any{"principalArn": principal}}
	cases := map[string]struct {
		parameters map[string]any
		observed   map[string]*fnv1.Resource
		want       []string
	}{
		"NothingObserved": {
			parameters: admin,
			want:       []string{securityGroup, clusterAuth, nodeGroup, accessEntry, accessPolicy, vpcCNI, podIdentityAgent, podIdentity, ebsCSIDriver},
		},
		// No access resource is asked for, so none waits.
		"NoPrincipal": {
			want: []string{securityGroup, clusterAuth, nodeGroup, vpcCNI, podIdentityAgent, podIdentity, ebsCSIDriver},
		},
		// The security group waits for its id, not for the cluster to be ready.
		"ClusterReportsTheSecurityGroup": {
			observed: map[string]*fnv1.Resource{string(keyCluster): observed(t, keyCluster, false)},
			want:     []string{clusterAuth, nodeGroup, vpcCNI, podIdentityAgent, podIdentity, ebsCSIDriver},
		},
		"ClusterReady": {
			parameters: admin,
			observed:   readyResources(t, keyCluster),
			want:       []string{nodeGroup, accessPolicy, vpcCNI, podIdentityAgent, ebsCSIDriver},
		},
		"NodeGroupNotReady": {
			observed: func() map[string]*fnv1.Resource {
				r := readyResources(t, keyCluster, keyClusterAuth, keyVPCCNIAddon, keyEBSCSIDriverPodIdentity)
				r[string(keyNodeGroup)] = observed(t, keyNodeGroup, false)
				return r
			}(),
			want: []string{podIdentityAgent, ebsCSIDriver},
		},
		"EverythingObserved": {
			parameters: admin,
			observed:   readyResources(t, slices.Collect(maps.Keys(kinds))...),
		},
		// What exists waits for nothing, whatever is unready.
		"EverythingObservedNotReady": {
			parameters: admin,
			observed: func() map[string]*fnv1.Resource {
				r := map[string]*fnv1.Resource{}
				for name := range kinds {
					r[string(name)] = observed(t, name, false)
				}
				return r
			}(),
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			rsp := run(t, &fnv1.RunFunctionRequest{Observed: &fnv1.State{Composite: xr(t, tc.parameters), Resources: tc.observed}})
			var got []string
			for _, r := range rsp.GetResults() {
				if r.GetSeverity() != fnv1.Severity_SEVERITY_NORMAL {
					t.Errorf("result %q: want severity Normal, got %s", r.GetMessage(), r.GetSeverity())
				}
				got = append(got, r.GetMessage())
			}
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("messages (-want +got):\n%s", diff)
			}
		})
	}
}

type configMap struct {
	noValidate
	name resource.Name
}

func (c configMap) Build(*input) (built, error) {
	resources, err := toComposedResources(map[resource.Name]any{c.name: map[string]any{"apiVersion": "v1", "kind": "ConfigMap"}})
	return built{resources: resources}, err
}

// Without the error one of the two resources would silently be missing.
func TestDuplicateResourceName(t *testing.T) {
	in, err := newInput(&fnv1.RunFunctionRequest{Observed: &fnv1.State{Composite: xr(t, nil)}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := compose(in, []component{configMap{name: "a"}, configMap{name: "b"}}, nil); err != nil {
		t.Errorf("different names: %v", err)
	}
	_, err = compose(in, []component{configMap{name: "a"}, configMap{name: "a"}}, nil)
	if err == nil || err.Error() != "more than one component builds the resource a" {
		t.Errorf("same name: want an error naming it, got %v", err)
	}
}

// An error leaves what earlier pipeline steps desire as it was.
func TestInvalidInput(t *testing.T) {
	cases := map[string]struct {
		parameters map[string]any
		resources  []resource.Name
		want       string
	}{
		"UnknownExternalName": {
			parameters: map[string]any{"externalNames": map[string]any{"kubernetesClustr": "x"}},
			want:       "spec.parameters.externalNames has unknown key(s) [kubernetesClustr]; valid keys for this EKS are [",
		},
		"AccessKeyWithoutPrincipal": {
			parameters: map[string]any{"externalNames": map[string]any{string(keyAccessEntry(principal)): "x"}},
			want:       "spec.parameters.externalNames has unknown key(s) [" + string(keyAccessEntry(principal)) + "]; valid keys for this EKS are [",
		},
		"NoNodes": {
			parameters: map[string]any{"nodes": map[string]any{"count": 0, "instanceType": "m5.large"}},
			want:       "spec.parameters.nodes.count must be at least 1",
		},
		"MissingParameters": {
			parameters: map[string]any{"region": nil, "nodes": nil},
			want:       "required but not set: spec.parameters.region, spec.parameters.nodes.count, spec.parameters.nodes.instanceType",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			earlier := mustStruct(t, map[string]any{"apiVersion": "v1", "kind": "ConfigMap"})
			rsp := run(t, &fnv1.RunFunctionRequest{
				Observed: &fnv1.State{Composite: xr(t, tc.parameters), Resources: readyResources(t, tc.resources...)},
				Desired:  &fnv1.State{Resources: map[string]*fnv1.Resource{"earlier": earlier}},
			})
			f := fatals(rsp)
			if len(f) != 1 || !strings.HasPrefix(f[0], tc.want) {
				t.Errorf("fatal results: want one starting with %q, got %q", tc.want, f)
			}
			if got := slices.Collect(maps.Keys(rsp.GetDesired().GetResources())); !slices.Equal(got, []string{"earlier"}) {
				t.Errorf("desired resources: want only the earlier step's, got %v", got)
			}
		})
	}
}

func TestStatus(t *testing.T) {
	report := func(name resource.Name, atProvider map[string]any) *fnv1.Resource {
		return mustStruct(t, map[string]any{"metadata": map[string]any{"name": "observed-" + strings.ToLower(string(name))}, "status": map[string]any{"atProvider": atProvider}})
	}
	cases := map[string]struct {
		resources map[string]*fnv1.Resource
		want      map[string]any
	}{
		"NothingObserved": {
			want: map[string]any{"clusterName": nil, "clusterArn": nil, "nodeGroupArn": nil, "oidcIssuerUrl": "", "nodeGroup": map[string]any{"instanceType": ""}},
		},
		"NoARNReported": {
			resources: map[string]*fnv1.Resource{
				string(keyCluster):   report(keyCluster, map[string]any{"id": "x"}),
				string(keyNodeGroup): report(keyNodeGroup, map[string]any{}),
			},
			want: map[string]any{"clusterName": "observed-kubernetescluster", "nodeGroupArn": nil, "oidcIssuerUrl": "", "nodeGroup": map[string]any{"instanceType": ""}},
		},
		"Everything": {
			resources: map[string]*fnv1.Resource{
				string(keyCluster): report(keyCluster, map[string]any{
					"arn": "arn:cluster", "identity": []any{map[string]any{"oidc": []any{map[string]any{"issuer": "https://oidc"}}}},
				}),
				string(keyNodeGroup): report(keyNodeGroup, map[string]any{"arn": "arn:nodes", "instanceTypes": []any{"m5.large", "m6.large"}}),
			},
			want: map[string]any{
				"clusterName": "observed-kubernetescluster", "clusterArn": "arn:cluster", "nodeGroupArn": "arn:nodes", "oidcIssuerUrl": "https://oidc",
				"nodeGroup": map[string]any{"instanceType": "m5.large"},
			},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			rsp := run(t, &fnv1.RunFunctionRequest{
				Observed: &fnv1.State{Composite: xr(t, nil), Resources: tc.resources},
				Desired:  &fnv1.State{Composite: mustStruct(t, map[string]any{"status": map[string]any{"earlier": "step"}})},
			})
			got := rsp.GetDesired().GetComposite().GetResource().AsMap()["status"]
			if diff := cmp.Diff(map[string]any{"earlier": "step", "eks": tc.want}, got); diff != "" {
				t.Errorf("status (-want +got):\n%s", diff)
			}
		})
	}
}

// Others build on a resource only when all its conditions are True and the
// provider has reported its state.
func TestIsReady(t *testing.T) {
	condition := func(typ, status string) any { return map[string]any{"type": typ, "status": status} }
	cases := map[string]struct {
		status map[string]any
		want   bool
	}{
		"Ready":           {map[string]any{"atProvider": map[string]any{}, "conditions": []any{condition("Ready", "True"), condition("Synced", "True")}}, true},
		"NotSynced":       {map[string]any{"atProvider": map[string]any{}, "conditions": []any{condition("Ready", "True"), condition("Synced", "False")}}, false},
		"NoConditions":    {map[string]any{"atProvider": map[string]any{}, "conditions": []any{}}, false},
		"NothingReported": {map[string]any{"conditions": []any{condition("Ready", "True")}}, false},
		"NoStatus":        {nil, false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			in, err := newInput(&fnv1.RunFunctionRequest{Observed: &fnv1.State{
				Composite: xr(t, nil),
				Resources: map[string]*fnv1.Resource{string(keyCluster): mustStruct(t, map[string]any{"status": tc.status})},
			}})
			if err != nil {
				t.Fatal(err)
			}
			if in.ready[keyCluster] != tc.want {
				t.Errorf("ready: want %v, got %v", tc.want, in.ready[keyCluster])
			}
		})
	}
}

// Every AWS resource takes the XR's management policies, but the ClusterAuth:
// its controller rejects any but the default.
func TestManagementPolicies(t *testing.T) {
	want := []any{"Create", "Observe", "Update", "LateInitialize"}
	rsp := run(t, &fnv1.RunFunctionRequest{Observed: &fnv1.State{
		Composite: xr(t, map[string]any{"managementPolicies": want, "iam": map[string]any{"principalArn": principal}}),
		Resources: readyResources(t, slices.Collect(maps.Keys(kinds))...),
	}})
	for name, kind := range kinds {
		if kind[1] == "ProviderConfig" {
			continue
		}
		want := want
		if name == keyClusterAuth {
			want = []any{"*"}
		}
		spec, _ := rsp.GetDesired().GetResources()[string(name)].GetResource().AsMap()["spec"].(map[string]any)
		if diff := cmp.Diff(want, spec["managementPolicies"]); diff != "" {
			t.Errorf("%s: managementPolicies (-want +got):\n%s", name, diff)
		}
	}
}

// A name that appears on, or disappears from, a live resource replaces it.
func TestNaming(t *testing.T) {
	providerConfigs := map[resource.Name]any{keyProviderConfigHelm: "shop", keyProviderConfigKubernetes: "shop"}
	deterministic := map[resource.Name]any{
		keyCluster: "shop-eks", keyControlPlaneRole: "shop-eks-controlplane", keyNodeGroupRole: "shop-eks-nodegroup",
		keyNodeGroup: "shop-ng-public", keyEBSCSIDriverRole: "shop-ebs-csi",
	}
	maps.Copy(deterministic, providerConfigs)
	for naming, want := range map[string]map[resource.Name]any{"Generated": providerConfigs, "Deterministic": deterministic} {
		t.Run(naming, func(t *testing.T) {
			rsp := run(t, &fnv1.RunFunctionRequest{Observed: &fnv1.State{
				Composite: xr(t, map[string]any{"naming": naming}),
				Resources: readyResources(t, slices.Collect(maps.Keys(kinds))...),
			}})
			got := map[resource.Name]any{}
			for name, r := range rsp.GetDesired().GetResources() {
				if metadata, _ := r.GetResource().AsMap()["metadata"].(map[string]any); metadata["name"] != nil {
					got[resource.Name(name)] = metadata["name"]
				}
			}
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("names (-want +got):\n%s", diff)
			}
		})
	}
}

// Only the ProviderConfigs are marked ready: nothing else in the pipeline can
// judge them. function-auto-ready judges the rest.
func TestReadiness(t *testing.T) {
	rsp := run(t, &fnv1.RunFunctionRequest{Observed: &fnv1.State{Composite: xr(t, nil), Resources: readyResources(t, slices.Collect(maps.Keys(kinds))...)}})
	for name, r := range rsp.GetDesired().GetResources() {
		want := fnv1.Ready_READY_UNSPECIFIED
		if name == string(keyProviderConfigHelm) || name == string(keyProviderConfigKubernetes) {
			want = fnv1.Ready_READY_TRUE
		}
		if r.GetReady() != want {
			t.Errorf("%s: ready: want %v, got %v", name, want, r.GetReady())
		}
	}
}
