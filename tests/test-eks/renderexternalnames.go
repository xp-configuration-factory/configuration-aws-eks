package main

// A key of spec.parameters.externalNames sets crossplane.io/external-name on that composed resource and on no other.
// The two sha256 keys exist only for the iam.principalArn they are derived from. The cluster security group always
// takes the id the observed cluster reports.

import "fmt"

func externalNamesCases() []testCase {
	// Everything open: a ready cluster that reports its security group, and every gated resource observed.
	open := []any{observeWith("kubernetesCluster", "ready", obj{"vpcConfig": obj{"clusterSecurityGroupId": rSGID}}, "")}
	for _, k := range []string{
		"kubernetesClusterAuth",
		"vpc-cni-addon",
		"nodeGroupPublic",
		"ebsCSIDriverPodIdentityAssociation",
		accessEntryKey, // the policy association waits for the entry
		"aws-ebs-csi-driver-addon",
		"eks-pod-identity-agent-addon",
	} {
		open = append(open, observe(k))
	}

	extName := func(i int) string { return fmt.Sprintf("adopted-%d", i) }

	expected := func(keys []string) []any {
		var out []any
		for i, k := range allKeys {
			switch {
			case k == "clusterSecurityGroupImport":
				out = append(out, composed(k, withExternalName(rSGID)))
			case contains(keys, k):
				out = append(out, composed(k, withExternalName(extName(i))))
			default:
				out = append(out, composed(k, noExternalName))
			}
		}
		return out
	}

	mk := func(name string, keys []string) testCase {
		names := obj{}
		for i, k := range allKeys {
			if contains(keys, k) {
				names[k] = extName(i)
			}
		}
		return renderCase(name, obj{"iam": obj{"principalArn": rPrincipal}, "externalNames": names}, open, expected(keys))
	}

	var odd, even []string
	for i, k := range allKeys {
		if i%2 == 1 {
			odd = append(odd, k)
		} else {
			even = append(even, k)
		}
	}
	return []testCase{
		mk("external-names-every-key", allKeys),
		mk("external-names-odd-keys", odd),
		mk("external-names-even-keys", even),
	}
}
