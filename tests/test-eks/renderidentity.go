package main

// Identity of every composed resource: its composition-resource-name, the metadata.name the function sets (naming
// Deterministic) or leaves to Crossplane (Generated), and the external name it sets or leaves out.

func identityCases() []testCase {

	// Unnamed by the function: Crossplane names it after the XR, and no external name.
	unnamed := func(key string) obj { return composed(key, merge(generated, noExternalName)) }
	named := func(key, stable string) obj { return composed(key, merge(obj{"name": stable}, noExternalName)) }

	// The ProviderConfigs are named after the id, whatever the naming mode.
	var providerConfigs []any
	for _, k := range usersKeys {
		providerConfigs = append(providerConfigs, composed(k, merge(obj{"name": rID, "generateName": rID + "-"}, noExternalName)))
	}

	firstRender := []string{
		"controlplaneRole",
		"kubernetesCluster",
		"nodegroupRole",
		"ebsCSIDriverRole",
	}
	var generatedFirstRender []any
	for _, k := range firstRender {
		generatedFirstRender = append(generatedFirstRender, unnamed(k))
	}
	deterministicFirstRender := []any{
		named("controlplaneRole", rID+"-eks-controlplane"),
		named("kubernetesCluster", rID+"-eks"),
		named("nodegroupRole", rID+"-eks-nodegroup"),
		named("ebsCSIDriverRole", rID+"-ebs-csi"),
	}

	// A cluster that reports its security group, and one that does not.
	cluster := observe("kubernetesCluster")
	clusterWithSG := observeWith("kubernetesCluster", "ready", obj{"vpcConfig": obj{"clusterSecurityGroupId": rSGID}}, "")

	// The resources that open one by one as the observed ones become ready.
	securityGroup := composed("clusterSecurityGroupImport", merge(generated, withExternalName(rSGID)))

	return []testCase{
		renderCase("identity-generated-names", withPrincipal, nil,
			concat(generatedFirstRender, providerConfigs, []any{expectXr(refs(6))})),
		renderCase("identity-deterministic-names", merge(obj{"naming": "Deterministic"}, withPrincipal), nil,
			concat(deterministicFirstRender, providerConfigs, []any{expectXr(refs(6))})),
		// The node group is named {id}-ng-public once its gate opens.
		renderCase("identity-deterministic-node-group", obj{"naming": "Deterministic"}, []any{observe("vpc-cni-addon")}, []any{
			named("nodeGroupPublic", rID+"-ng-public"),
			composed("kubernetesCluster", obj{"(name == 'shop-eks')": true}),
			expectXr(refs(8)),
		}),
		renderCase("identity-generated-node-group", obj{}, []any{observe("vpc-cni-addon")}, []any{
			unnamed("nodeGroupPublic"),
			expectXr(refs(8)),
		}),
		// Each gate that opens composes a resource Crossplane names itself.
		renderCase("identity-cluster-ready-with-security-group", obj{}, []any{clusterWithSG}, []any{
			unnamed("kubernetesClusterAuth"),
			unnamed("ebsCSIDriverPodIdentityAssociation"),
			securityGroup,
			expectXr(refs(9)),
		}),
		renderCase("identity-cluster-ready", obj{}, []any{cluster}, []any{
			unnamed("kubernetesClusterAuth"),
			unnamed("ebsCSIDriverPodIdentityAssociation"),
			expectXr(refs(8)),
		}),
		// The access entry names the cluster as well; the policy association waits for the entry.
		renderCase("identity-access-cluster-ready", withPrincipal, []any{cluster}, []any{
			unnamed("kubernetesClusterAuth"),
			unnamed("ebsCSIDriverPodIdentityAssociation"),
			unnamed(accessEntryKey),
			expectXr(refs(9)),
		}),
		renderCase("identity-access-entry-ready", withPrincipal, []any{cluster, observe(accessEntryKey)}, []any{
			unnamed(accessPolicyKey),
			expectXr(refs(10)),
		}),
		renderCase("identity-deterministic-access-entry-ready", merge(obj{"naming": "Deterministic"}, withPrincipal),
			[]any{cluster, observe(accessEntryKey)}, []any{
				unnamed("ebsCSIDriverPodIdentityAssociation"),
				unnamed(accessPolicyKey),
				expectXr(refs(10)),
			}),
		renderCase("identity-cluster-auth-ready", obj{}, []any{cluster, observe("kubernetesClusterAuth")}, []any{
			unnamed("vpc-cni-addon"),
			expectXr(refs(9)),
		}),
		renderCase("identity-vpc-cni-ready", obj{}, []any{cluster, observe("kubernetesClusterAuth"), observe("vpc-cni-addon")}, []any{
			unnamed("nodeGroupPublic"),
			expectXr(refs(10)),
		}),
		renderCase("identity-pod-identity-and-node-group-ready", obj{}, []any{
			cluster,
			observe("kubernetesClusterAuth"),
			observe("vpc-cni-addon"),
			observe("nodeGroupPublic"),
			observe("ebsCSIDriverPodIdentityAssociation"),
		}, []any{
			unnamed("aws-ebs-csi-driver-addon"),
			unnamed("eks-pod-identity-agent-addon"),
			expectXr(refs(12)),
		}),
		// The pod identity agent only needs the node group, the EBS driver also the association.
		renderCase("identity-node-group-ready", obj{}, []any{observe("nodeGroupPublic")}, []any{
			unnamed("eks-pod-identity-agent-addon"),
			expectXr(refs(8)),
		}),
		renderCase("identity-pod-identity-association-ready", obj{}, []any{observe("ebsCSIDriverPodIdentityAssociation")}, []any{
			expectXr(refs(7)),
		}),
	}
}
