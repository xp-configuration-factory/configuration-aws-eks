package main

// Deletion ordering: 7 resources, each used by both ProviderConfigs, 14 Usages. A Usage is composed once the used
// resource is ready, and kept while it exists.

import (
	"fmt"
	"strings"
)

func usageReason(used, user string) string {
	return fmt.Sprintf("%s must stay until every in-cluster resource using %s is deleted", used, user)
}

// usage is the Usage as the function writes it: the observed names on both sides, and no name of its own unless an
// earlier reconcile left one.
func usage(used, user string, kept bool) obj {
	var name obj
	if kept {
		name = obj{"name": "obs-" + strings.ToLower(usageName(used, user))}
	} else {
		name = generated
	}
	return obj{
		"apiVersion": "protection.crossplane.io/v1beta1",
		"kind":       "Usage",
		"metadata": merge(obj{
			"annotations": obj{resourceNameAnnotation: usageName(used, user)},
			"namespace":   rNS,
		}, noExternalName, name),
		"spec": obj{
			"replayDeletion": true,
			"reason":         usageReason(used, user),
			"of": obj{
				"apiVersion":  kinds[used].apiVersion,
				"kind":        kinds[used].kind,
				"resourceRef": obj{"name": mockName(used)},
			},
			"by": obj{
				"apiVersion":  kinds[user].apiVersion,
				"kind":        kinds[user].kind,
				"resourceRef": obj{"name": mockName(user)},
			},
		},
	}
}

func usageList(used, users, kept []string) []any {
	var out []any
	for _, u := range used {
		for _, b := range users {
			out = append(out, usage(u, b, contains(kept, u)))
		}
	}
	return out
}

func usageCount(n int) obj { return expectXr(refCount(-1, n)) }

// observeUsed observes every used resource, the ones in notReady in the state st and the others ready.
func observeUsed(notReady []string, st string) []any {
	var out []any
	for _, u := range usedKeys {
		if contains(notReady, u) {
			out = append(out, observeIn(u, st))
		} else {
			out = append(out, observe(u))
		}
	}
	return out
}

func usagesCases() []testCase {
	unready := []string{"notReady", "noAtProvider", "noConditions"}

	var existing []any
	for _, u := range usedKeys {
		for _, b := range usersKeys {
			existing = append(existing, observeUsage(u, b))
		}
	}

	out := []testCase{
		renderCase("usages-every-used-resource-by-both-provider-configs", obj{},
			concat(observeUsed(nil, "notReady"), observeUsers()),
			concat(usageList(usedKeys, usersKeys, nil), []any{usageCount(14)})),
		renderCase("usages-stay-while-every-used-resource-is-not-ready", obj{},
			concat(observeUsed(usedKeys, "notReady"), observeUsers(), existing),
			concat(usageList(usedKeys, usersKeys, usedKeys), []any{usageCount(14)})),
		// A Usage needs both sides observed.
		renderCase("usages-only-helm-provider-config", obj{},
			concat(observeUsed(nil, "notReady"), []any{observeIn(helmConfigKey, "noConditions")}),
			concat(usageList(usedKeys, []string{helmConfigKey}, nil), []any{usageCount(7)})),
		renderCase("usages-only-kubernetes-provider-config", obj{},
			concat(observeUsed(nil, "notReady"), []any{observeIn(k8sConfigKey, "noConditions")}),
			concat(usageList(usedKeys, []string{k8sConfigKey}, nil), []any{usageCount(7)})),
		renderCase("usages-no-provider-config", obj{}, observeUsed(nil, "notReady"), []any{usageCount(0)}),
		renderCase("usages-used-resource-not-observed", obj{},
			concat(observeAll(without(usedKeys, "nodeGroupPublic"), "ready"), observeUsers()),
			concat(usageList(without(usedKeys, "nodeGroupPublic"), usersKeys, nil), []any{usageCount(12)})),
	}

	for i, u := range usedKeys {
		st := unready[i%3]
		var itsUsages []any
		for _, b := range usersKeys {
			itsUsages = append(itsUsages, observeUsage(u, b))
		}
		// Not ready and no Usage yet: the two Usages of this resource wait.
		out = append(out, renderCase("usages-wait-for-"+strings.ToLower(u), obj{},
			concat(observeUsed([]string{u}, st), observeUsers()),
			concat(usageList(without(usedKeys, u), usersKeys, nil), []any{usageCount(12)})))
		// Not ready but its Usages exist: they stay.
		out = append(out, renderCase("usages-stay-with-"+strings.ToLower(u), obj{},
			concat(observeUsed([]string{u}, st), observeUsers(), itsUsages),
			concat(usageList(without(usedKeys, u), usersKeys, nil), usageList([]string{u}, usersKeys, []string{u}), []any{usageCount(14)})))
	}
	return out
}
