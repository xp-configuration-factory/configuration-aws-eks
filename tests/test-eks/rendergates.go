package main

// Each gate is `ready(opener) or exists(resource)`. A resource whose opener is not ready is composed only while it is
// observed; once it is not composed, Crossplane deletes it. Every case here observes an opener that is not ready (a
// condition False, or no status.atProvider), the resources behind it, and asserts the composed resources and their
// exact number.

// gateBehind is everything that sits behind kubernetesClusterAuth, in the order of the gates.
var gateBehind = []string{
	"kubernetesClusterAuth",
	"vpc-cni-addon",
	"nodeGroupPublic",
	"aws-ebs-csi-driver-addon",
	"eks-pod-identity-agent-addon",
}

var withPrincipal = obj{"iam": obj{"principalArn": rPrincipal}}

func observeAll(keys []string, st string) []any {
	var out []any
	for _, k := range keys {
		out = append(out, observeIn(k, st))
	}
	return out
}

func composedAll(keys ...string) []any {
	var out []any
	for _, k := range keys {
		out = append(out, composed(k))
	}
	return out
}

// gateKept: the opener is not ready and everything behind its gate is observed, not ready either: all of it stays
// composed (the base seven plus what is observed).
func gateKept(st string) []testCase {
	behind := gateBehind
	return []testCase{
		renderCase("gate-cluster-auth-kept-"+st, obj{}, observeAll(append([]string{"kubernetesCluster"}, behind...), st),
			concat(composedAll(behind...), []any{expectXr(refs(11))})),
		renderCase("gate-vpc-cni-kept-"+st, obj{}, observeAll(behind, st),
			concat(composedAll(behind...), []any{expectXr(refs(11))})),
		renderCase("gate-node-group-kept-"+st, obj{}, observeAll(behind[1:], st),
			concat(composedAll(behind[1:]...), []any{expectXr(refs(10))})),
		// The EBS driver needs the association and the node group: each one not ready on its own.
		renderCase("gate-ebs-driver-kept-association-"+st, obj{}, []any{
			observeIn("ebsCSIDriverPodIdentityAssociation", st),
			observe("nodeGroupPublic"),
			observeIn("aws-ebs-csi-driver-addon", st),
		}, concat(composedAll("nodeGroupPublic", "aws-ebs-csi-driver-addon"), []any{expectXr(refs(10))})),
		renderCase("gate-ebs-driver-kept-node-group-"+st, obj{}, []any{
			observe("ebsCSIDriverPodIdentityAssociation"),
			observeIn("nodeGroupPublic", st),
			observeIn("aws-ebs-csi-driver-addon", st),
		}, concat(composedAll("nodeGroupPublic", "aws-ebs-csi-driver-addon"), []any{expectXr(refs(9))})),
		renderCase("gate-pod-identity-agent-kept-"+st, obj{}, observeAll([]string{"nodeGroupPublic", "eks-pod-identity-agent-addon"}, st),
			concat(composedAll("nodeGroupPublic", "eks-pod-identity-agent-addon"), []any{expectXr(refs(8))})),
		// What names the cluster stays once it exists, while the cluster is not ready.
		renderCase("gate-pod-identity-kept-"+st, obj{}, []any{observeIn("kubernetesCluster", st), observe("ebsCSIDriverPodIdentityAssociation")}, []any{
			composed("ebsCSIDriverPodIdentityAssociation"),
			expectXr(refs(7)),
		}),
		renderCase("gate-access-entry-kept-"+st, withPrincipal, []any{observeIn("kubernetesCluster", st), observe(accessEntryKey)}, []any{
			composed(accessEntryKey),
			expectXr(refs(7)),
		}),
		renderCase("gate-access-policy-kept-"+st, withPrincipal, []any{
			observeIn("kubernetesCluster", st),
			observeIn(accessEntryKey, st),
			observe(accessPolicyKey),
		}, []any{
			composed(accessEntryKey),
			composed(accessPolicyKey),
			expectXr(refs(8)),
		}),
	}
}

// gateClosed: the opener is not ready and nothing behind it is observed: the gate stays closed.
func gateClosed(st string) []testCase {
	return []testCase{
		renderCase("gate-cluster-auth-closed-"+st, obj{}, []any{observeIn("kubernetesCluster", st)}, []any{
			expectXr(refs(6)),
		}),
		// Everything that names the cluster waits for it: AWS has no such cluster before, and the provider does not
		// retry the creation. The count is the base six, so neither the association nor the access resources are there.
		renderCase("gate-pod-identity-closed-cluster-"+st, obj{}, []any{observeIn("kubernetesCluster", st)}, []any{
			composed("kubernetesCluster"),
			expectXr(refs(6)),
		}),
		renderCase("gate-access-entry-closed-cluster-"+st, withPrincipal, []any{observeIn("kubernetesCluster", st)}, []any{
			composed("kubernetesCluster"),
			expectXr(refs(6)),
		}),
		// The policy association waits for the entry as well.
		renderCase("gate-access-policy-closed-entry-"+st, withPrincipal, []any{observe("kubernetesCluster"), observeIn(accessEntryKey, st)}, []any{
			composed(accessEntryKey),
			composed("ebsCSIDriverPodIdentityAssociation"),
			expectXr(refs(9)),
		}),
		renderCase("gate-vpc-cni-closed-"+st, obj{}, []any{observeIn("kubernetesClusterAuth", st)}, []any{
			composed("kubernetesClusterAuth"),
			expectXr(refs(7)),
		}),
		renderCase("gate-node-group-closed-"+st, obj{}, []any{observeIn("vpc-cni-addon", st)}, []any{
			composed("vpc-cni-addon"),
			expectXr(refs(7)),
		}),
		renderCase("gate-ebs-driver-closed-node-group-"+st, obj{}, []any{
			observe("ebsCSIDriverPodIdentityAssociation"),
			observeIn("nodeGroupPublic", st),
		}, []any{
			composed("nodeGroupPublic"),
			expectXr(refs(8)),
		}),
		renderCase("gate-ebs-driver-closed-association-"+st, obj{}, []any{
			observeIn("ebsCSIDriverPodIdentityAssociation", st),
			observe("nodeGroupPublic"),
		}, []any{
			composed("nodeGroupPublic"),
			composed("eks-pod-identity-agent-addon"),
			expectXr(refs(9)),
		}),
	}
}

// gateEveryKept: every kind of not ready, on every gate at once.
func gateEveryKept(st string) []testCase {
	return []testCase{
		renderCase("gate-all-kept-"+st, obj{},
			observeAll(append([]string{"kubernetesCluster", "ebsCSIDriverPodIdentityAssociation"}, gateBehind...), st),
			concat(composedAll(gateBehind...), []any{expectXr(refs(12))})),
	}
}

func gateSecurityGroup() []testCase {
	reportsID := obj{"vpcConfig": obj{"clusterSecurityGroupId": rSGID}}
	return []testCase{
		// The security group is not gated on readiness: the id is enough.
		renderCase("gate-security-group-opens-on-id-not-readiness", obj{},
			[]any{observeWith("kubernetesCluster", "notReady", reportsID, "")}, []any{
				composed("clusterSecurityGroupImport", withExternalName(rSGID)),
				expectXr(refs(7)),
			}),
		// An existing security group does not keep it once the id is gone.
		renderCase("gate-security-group-closed-id-gone", obj{}, []any{
			observeWith("kubernetesCluster", "ready", obj{"vpcConfig": obj{}}, ""),
			observe("clusterSecurityGroupImport"),
		}, []any{
			composed("kubernetesClusterAuth"),
			expectXr(refs(8)),
		}),
		renderCase("gate-security-group-closed-no-cluster", obj{}, []any{observe("clusterSecurityGroupImport")}, []any{
			expectXr(refs(6)),
		}),
		renderCase("gate-security-group-kept-while-id-reported", obj{}, []any{
			observeWith("kubernetesCluster", "ready", reportsID, ""),
			observe("clusterSecurityGroupImport"),
		}, []any{
			composed("clusterSecurityGroupImport", withExternalName(rSGID)),
			expectXr(refs(9)),
		}),
	}
}

func gatesCases() []testCase {
	var out []testCase
	for _, st := range []string{"notReady", "noAtProvider"} {
		out = append(out, gateKept(st)...)
		out = append(out, gateClosed(st)...)
	}
	out = append(out, gateEveryKept("notSynced")...)
	out = append(out, gateEveryKept("noConditions")...)
	return append(out, gateSecurityGroup()...)
}
