// Package main generates the composition tests of the EKS composition: the render of every composed resource, each
// gate with the resources behind it observed, every Usage, the external names, the status and the parameters with their
// defaults.
//
// A CompositionTest cannot assert a Fatal result, so two renders that end in one (an unknown externalNames key, a node
// count of 0 once the node group's gate is open) are covered by the unit tests of the function.
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"k8s.io/utils/ptr"
	"sigs.k8s.io/yaml"

	metav1 "dev.upbound.io/models/io/k8s/meta/v1"
	metav1alpha1 "dev.upbound.io/models/io/upbound/dev/meta/v1alpha1"
)

const (
	compositionPath = "apis/eks/composition.yaml"
	xrdPath         = "apis/eks/definition.yaml"
)

func main() {
	var tests []metav1alpha1.CompositionTest
	for _, suite := range [][]metav1alpha1.CompositionTest{
		adoptionTests(),
		clusterSecurityGroupTests(),
		iamTests(),
		managementPolicyTests(),
		sequenceTests(),
		renderTests(),
	} {
		tests = append(tests, suite...)
	}
	if len(tests) == 0 { // an empty items list is not an error to up: the run just has fewer tests
		fmt.Fprintln(os.Stderr, "no tests generated")
		os.Exit(1)
	}
	out, err := yaml.Marshal(map[string]any{"items": tests})
	if err != nil {
		fmt.Fprintf(os.Stderr, "encoding YAML: %v\n", err)
		os.Exit(1)
	}
	fmt.Print(string(out))
}

// testCase is one CompositionTest: the XR (inline, or the path of an example), the observed resources and the
// expectations.
type testCase struct {
	name     string
	xr       any    // the XR, defined inline
	xrPath   string // or the path of an example XR, from the project root
	timeout  int
	observed []any
	asserts  []any
}

func (c testCase) build() metav1alpha1.CompositionTest {
	spec := &metav1alpha1.CompositionTestSpec{
		CompositionPath: ptr.To(compositionPath),
		XrdPath:         ptr.To(xrdPath),
		TimeoutSeconds:  ptr.To(c.timeout),
		Validate:        ptr.To(false),
	}
	if c.xrPath != "" {
		spec.XrPath = ptr.To(c.xrPath)
	} else {
		spec.Xr = ptr.To(toItem[metav1alpha1.CompositionTestSpecXr](c.xr))
	}
	if len(c.observed) > 0 {
		obs := resourcesToItems[metav1alpha1.CompositionTestSpecObservedResourcesItem](c.observed...)
		spec.ObservedResources = &obs
	}
	ar := resourcesToItems[metav1alpha1.CompositionTestSpecAssertResourcesItem](c.asserts...)
	spec.AssertResources = &ar
	return metav1alpha1.CompositionTest{
		APIVersion: ptr.To(metav1alpha1.CompositionTestAPIVersionmetaDevUpboundIoV1Alpha1),
		Kind:       ptr.To(metav1alpha1.CompositionTestKindCompositionTest),
		Metadata:   &metav1.ObjectMeta{Name: ptr.To(c.name)},
		Spec:       spec,
	}
}

func toItem[T any](r any) T {
	var item T
	bs, err := json.Marshal(r)
	if err == nil {
		err = json.Unmarshal(bs, &item)
	}
	if err != nil {
		panic(fmt.Sprintf("converting item: %v", err))
	}
	return item
}

func resourcesToItems[T any](resources ...any) []T {
	items := make([]T, 0, len(resources))
	for _, r := range resources {
		items = append(items, toItem[T](r))
	}
	return items
}

// asMap is a typed resource as the loose map the test model carries for observed resources, which is how the
// observed state (a status the provider reports) is added to it.
func asMap(r any) map[string]any { return toItem[map[string]any](r) }

// observed is a resource as the control plane has it: named, in the XR's namespace, with a status.
func observed(r any, name string, status map[string]any) map[string]any {
	m := asMap(r)
	md, _ := m["metadata"].(map[string]any)
	if md == nil {
		md = map[string]any{}
		m["metadata"] = md
	}
	md["name"] = name
	md["namespace"] = namespace
	if status != nil {
		m["status"] = status
	}
	return m
}

// readyConditions are the conditions of a resource that is Ready and Synced.
func readyConditions() []any {
	cond := func(reason, typ string) map[string]any {
		return map[string]any{"reason": reason, "status": "True", "type": typ, "lastTransitionTime": "2026-01-01T00:00:00Z"}
	}
	return []any{cond("Available", "Ready"), cond("Success", "LastAsyncOperation"), cond("ReconcileSuccess", "Synced")}
}
