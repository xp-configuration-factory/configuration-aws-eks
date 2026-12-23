package main

import (
	"fmt"
	"maps"

	"github.com/crossplane/function-sdk-go/resource"
)

// A usageEdge keeps the resource Of until the resource By is deleted. Both are
// composition resource names, of any component.
type usageEdge struct{ Of, By resource.Name }

// deletionOrderingUsages composes a Usage for every edge.
//
// Every Release and Object that runs in the cluster uses one of its
// ProviderConfigs, and a ProviderConfig can't be deleted while it is used.
// Keeping what the in-cluster resources need until both ProviderConfigs are
// gone therefore lets all of them uninstall first, whoever composed them.
// Otherwise they lose the connection and hang in deletion, and load balancers,
// security groups and volumes that their workloads made are left in AWS.
//
// Crossplane assigns most names, so an edge waits until both sides are
// observed. It also waits until Of is ready, or its Usage exists: a Usage
// labels the resource it protects, and an update while that is being created
// can lose the result of the creation.
func deletionOrderingUsages(in *input, desired map[resource.Name]*resource.DesiredComposed, edges []usageEdge) error {
	usages := map[resource.Name]any{}
	for _, e := range edges {
		key := resource.Name(fmt.Sprintf("usage-%s-by-%s", e.Of, e.By))
		if !in.exists(e.Of) || !in.exists(e.By) || !in.createAfter(key, e.Of) {
			continue
		}
		of, by := desired[e.Of], desired[e.By]
		if of == nil || by == nil {
			continue
		}
		usages[key] = map[string]any{
			"apiVersion": "protection.crossplane.io/v1beta1",
			"kind":       "Usage",
			"spec": map[string]any{
				"replayDeletion": true,
				"reason":         fmt.Sprintf("%s must stay until every in-cluster resource using %s is deleted", e.Of, e.By),
				"of":             usageSide(of, in.observed[e.Of]),
				"by":             usageSide(by, in.observed[e.By]),
			},
		}
	}
	resources, err := toComposedResources(usages)
	maps.Copy(desired, resources)
	return err
}

func usageSide(d *resource.DesiredComposed, o resource.ObservedComposed) map[string]any {
	return map[string]any{
		"apiVersion":  d.Resource.GetAPIVersion(),
		"kind":        d.Resource.GetKind(),
		"resourceRef": map[string]any{"name": o.Resource.GetName()},
	}
}
