package main

// status.eks on the XR: clusterName, clusterArn, oidcIssuerUrl, nodeGroupArn and nodeGroup.instanceType, read from the
// observed Cluster and NodeGroup, each with a value and with its absence. Absent is null, except the two strings that
// fall back to "".

const (
	statusCluster      = "payments-cluster-observed"
	statusNodeGroup    = "payments-nodegroup-observed"
	statusClusterARN   = "arn:aws:eks:eu-central-1:123456789012:cluster/payments-cluster"
	statusNodeGroupARN = "arn:aws:eks:eu-central-1:123456789012:nodegroup/payments-cluster/payments-ng/0a1b2c3d"
	statusIssuer       = "https://oidc.eks.eu-central-1.amazonaws.com/id/AAAA1111"
)

func statusCases() []testCase {
	// What status.eks holds with no observed Cluster and NodeGroup.
	absent := obj{
		"(clusterName == null)":  true,
		"(clusterArn == null)":   true,
		"oidcIssuerUrl":          "",
		"(nodeGroupArn == null)": true,
		"nodeGroup":              obj{"instanceType": ""},
	}
	status := func(eks obj) obj { return expectXr(obj{"status": obj{"eks": eks}}) }
	cluster := func(atp obj, st ...string) obj {
		return observeWith("kubernetesCluster", append(st, "ready")[0], atp, statusCluster)
	}
	nodeGroup := func(atp obj, st ...string) obj {
		return observeWith("nodeGroupPublic", append(st, "ready")[0], atp, statusNodeGroup)
	}

	return []testCase{
		renderCase("status-nothing-observed", obj{}, nil, []any{status(absent)}),
		renderCase("status-every-field", obj{}, []any{
			// The first identity entry, and its first oidc entry, win.
			cluster(obj{
				"arn": statusClusterARN,
				"identity": []any{
					obj{"oidc": []any{obj{"issuer": statusIssuer}, obj{"issuer": "https://oidc.example/id/BBBB2222"}}},
					obj{"oidc": []any{obj{"issuer": "https://oidc.example/id/CCCC3333"}}},
				},
			}),
			// The first instance type wins.
			nodeGroup(obj{"arn": statusNodeGroupARN, "instanceTypes": []any{"m5.xlarge", "m6i.large"}}),
		}, []any{status(obj{
			"clusterName":   statusCluster,
			"clusterArn":    statusClusterARN,
			"oidcIssuerUrl": statusIssuer,
			"nodeGroupArn":  statusNodeGroupARN,
			"nodeGroup":     obj{"instanceType": "m5.xlarge"},
		})}),
		// Observed, with nothing in status.atProvider yet: only the name.
		renderCase("status-observed-without-at-provider", obj{}, []any{
			observeWith("kubernetesCluster", "noAtProvider", obj{}, statusCluster),
			observeWith("nodeGroupPublic", "noAtProvider", obj{}, statusNodeGroup),
		}, []any{status(obj{
			"clusterName":            statusCluster,
			"(clusterArn == null)":   true,
			"oidcIssuerUrl":          "",
			"(nodeGroupArn == null)": true,
			"nodeGroup":              obj{"instanceType": ""},
		})}),
		// An atProvider without the fields.
		renderCase("status-at-provider-without-fields", obj{}, []any{
			cluster(obj{"id": "payments-cluster"}),
			nodeGroup(obj{"id": "payments-ng"}),
		}, []any{status(obj{
			"clusterName":            statusCluster,
			"(clusterArn == null)":   true,
			"oidcIssuerUrl":          "",
			"(nodeGroupArn == null)": true,
			"nodeGroup":              obj{"instanceType": ""},
		})}),
		renderCase("status-empty-identity-and-instance-types", obj{}, []any{
			cluster(obj{"arn": statusClusterARN, "identity": []any{}}),
			nodeGroup(obj{"arn": statusNodeGroupARN, "instanceTypes": []any{}}),
		}, []any{status(obj{
			"clusterName":   statusCluster,
			"clusterArn":    statusClusterARN,
			"oidcIssuerUrl": "",
			"nodeGroupArn":  statusNodeGroupARN,
			"nodeGroup":     obj{"instanceType": ""},
		})}),
		renderCase("status-identity-without-oidc", obj{}, []any{
			cluster(obj{"arn": statusClusterARN, "identity": []any{obj{"oidc": []any{}}}}),
		}, []any{status(obj{"clusterArn": statusClusterARN, "oidcIssuerUrl": ""})}),
		renderCase("status-oidc-without-issuer", obj{}, []any{
			cluster(obj{"arn": statusClusterARN, "identity": []any{obj{"oidc": []any{obj{}}}}}),
		}, []any{status(obj{"clusterArn": statusClusterARN, "oidcIssuerUrl": ""})}),
		renderCase("status-single-instance-type", obj{}, []any{
			nodeGroup(obj{"arn": statusNodeGroupARN, "instanceTypes": []any{"c7g.2xlarge"}}),
		}, []any{status(obj{"nodeGroupArn": statusNodeGroupARN, "nodeGroup": obj{"instanceType": "c7g.2xlarge"}})}),
		// The values are read whatever the readiness of what is observed.
		renderCase("status-read-from-resources-that-are-not-ready", obj{}, []any{
			cluster(obj{"arn": statusClusterARN, "identity": []any{obj{"oidc": []any{obj{"issuer": statusIssuer}}}}}, "notReady"),
			nodeGroup(obj{"arn": statusNodeGroupARN, "instanceTypes": []any{"m5.xlarge"}}, "notReady"),
		}, []any{status(obj{
			"clusterName":   statusCluster,
			"clusterArn":    statusClusterARN,
			"oidcIssuerUrl": statusIssuer,
			"nodeGroupArn":  statusNodeGroupARN,
			"nodeGroup":     obj{"instanceType": "m5.xlarge"},
		})}),
	}
}
