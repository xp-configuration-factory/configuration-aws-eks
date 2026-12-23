package main

// Everything the function reads comes from the XR's spec.parameters, completed with the XRD's defaults: the pipeline
// has no step that puts them in the context. A render with nothing but the required parameters shows the defaults, one
// with every parameter set to its own value shows each pass through.

func paramsCases() []testCase {
	open := []any{
		observeWith("kubernetesCluster", "ready", obj{"vpcConfig": obj{"clusterSecurityGroupId": rSGID}}, ""),
		observe("kubernetesClusterAuth"),
		observe("vpc-cni-addon"),
		observe(accessEntryKey), // the policy association waits for the entry
	}

	tags := func(key string) obj {
		return obj{"upbound.io/ctp-id": rID, "upbound.io/ctp-resource": key}
	}
	// What every managed resource renders but ClusterAuth, which pins its policies.
	common := func(ref string, policies []any) obj {
		return obj{
			"managementPolicies": policies,
			"providerConfigRef":  obj{"kind": "ProviderConfig", "name": ref},
		}
	}
	star := []any{"*"}
	secret := obj{
		"secretRef": obj{"name": rID + "-ekscluster", "namespace": rNS, "key": "kubeconfig"},
		"source":    "Secret",
	}
	custom := []any{"Create", "Observe", "Update", "LateInitialize"}
	publicSubnets := obj{"matchLabels": obj{
		"networks.aws.platform.upbound.io/network-id": rID,
		"access": "public",
	}}

	return []testCase{
		// Only what the XRD requires: its defaults reach the render.
		renderCase("parameters-defaults", obj{}, []any{observe("vpc-cni-addon")}, []any{
			expectXr(obj{"spec": obj{"parameters": obj{
				"id":                 rID,
				"region":             rRegion,
				"version":            "1.34",
				"naming":             "Generated",
				"providerConfigName": "default",
				"accessConfig":       obj{"authenticationMode": "CONFIG_MAP", "bootstrapClusterCreatorAdminPermissions": true},
				"nodes":              obj{"count": 3, "instanceType": "t3.small"},
			}}}),
			composed("kubernetesCluster", obj{}, merge(common("default", star), obj{
				"forProvider": obj{
					"region":       rRegion,
					"version":      "1.34",
					"tags":         tags("kubernetesCluster"),
					"accessConfig": obj{"authenticationMode": "CONFIG_MAP", "bootstrapClusterCreatorAdminPermissions": true},
				},
			})),
			composed("nodeGroupPublic", obj{}, merge(common("default", star), obj{
				"initProvider": obj{"scalingConfig": obj{"desiredSize": 3}},
				"forProvider": obj{
					"region":        rRegion,
					"instanceTypes": []any{"t3.small"},
					"scalingConfig": obj{"maxSize": 100, "minSize": 1},
				},
			})),
			composed("controlplaneRole", obj{}, common("default", star)),
			composed("nodegroupRole", obj{}, common("default", star)),
			composed("ebsCSIDriverRole", obj{}, common("default", star)),
			// The base six, the add-on observed and the node group behind it: no association, it waits for the cluster.
			expectXr(refs(8)),
		}),
		// The association names the cluster, so it is rendered once the cluster is ready.
		renderCase("parameters-defaults-cluster-ready", obj{}, []any{observe("kubernetesCluster")}, []any{
			composed("ebsCSIDriverPodIdentityAssociation", obj{}, common("default", star)),
		}),
		// Every parameter at a value of its own.
		renderCase("parameters-all-set", obj{
			"version":            "1.31",
			"providerConfigName": "aws-shop",
			"managementPolicies": []any{"Create", "Observe", "Update", "LateInitialize"},
			"accessConfig":       obj{"authenticationMode": "API", "bootstrapClusterCreatorAdminPermissions": false},
			"nodes":              obj{"count": 7, "instanceType": "m5.xlarge"},
			"iam":                obj{"principalArn": rPrincipal},
		}, open, []any{
			composed("kubernetesCluster", obj{}, merge(common("aws-shop", custom), obj{
				"forProvider": obj{
					"region":       rRegion,
					"version":      "1.31",
					"tags":         tags("kubernetesCluster"),
					"accessConfig": obj{"authenticationMode": "API", "bootstrapClusterCreatorAdminPermissions": false},
					"vpcConfig":    obj{"subnetIdSelector": publicSubnets},
				},
			})),
			composed("nodeGroupPublic", obj{}, merge(common("aws-shop", custom), obj{
				"initProvider": obj{"scalingConfig": obj{"desiredSize": 7}},
				"forProvider": obj{
					"region":           rRegion,
					"instanceTypes":    []any{"m5.xlarge"},
					"tags":             tags("nodeGroupPublic"),
					"subnetIdSelector": publicSubnets,
				},
			})),
			composed("controlplaneRole", obj{}, merge(common("aws-shop", custom), obj{"forProvider": obj{"tags": tags("controlplaneRole")}})),
			composed("nodegroupRole", obj{}, merge(common("aws-shop", custom), obj{"forProvider": obj{"tags": tags("nodegroupRole")}})),
			composed("ebsCSIDriverRole", obj{}, merge(common("aws-shop", custom), obj{"forProvider": obj{"tags": tags("ebsCSIDriverRole")}})),
			composed("ebsCSIDriverPodIdentityAssociation", obj{}, merge(common("aws-shop", custom), obj{
				"forProvider": obj{"region": rRegion, "tags": tags("ebsCSIDriverPodIdentityAssociation")},
			})),
			composed("clusterSecurityGroupImport", obj{}, merge(common("aws-shop", custom), obj{
				"forProvider": obj{"region": rRegion, "tags": obj{"eks.aws.platform.upbound.io/discovery": rID}},
			})),
			// ClusterAuth pins the default policies whatever is asked.
			composed("kubernetesClusterAuth", obj{}, merge(common("aws-shop", star), obj{
				"forProvider":                obj{"region": rRegion},
				"writeConnectionSecretToRef": obj{"name": rID + "-ekscluster"},
			})),
			composed("vpc-cni-addon", obj{}, merge(common("aws-shop", custom), obj{"forProvider": obj{"region": rRegion}})),
			composed(accessEntryKey, obj{}, merge(common("aws-shop", custom), obj{
				"forProvider": obj{"region": rRegion, "principalArn": rPrincipal},
			})),
			composed(accessPolicyKey, obj{}, merge(common("aws-shop", custom), obj{"forProvider": obj{"region": rRegion}})),
			// The ProviderConfigs of the new cluster read its kubeconfig, in the XR's namespace.
			composed("providerConfig-kubernetes", obj{"name": rID}, obj{"credentials": secret}),
			composed("providerConfig-helm", obj{"name": rID}, obj{"credentials": secret}),
		}),
		// An empty ProviderConfig name leaves the reference out, an empty policy list means the default.
		renderCase("parameters-empty-provider-config-and-policies", obj{"providerConfigName": "", "managementPolicies": []any{}}, nil, []any{
			composed("kubernetesCluster", obj{}, obj{"(providerConfigRef == null)": true, "managementPolicies": star}),
			composed("controlplaneRole", obj{}, obj{"(providerConfigRef == null)": true, "managementPolicies": star}),
		}),
		// No node is requested: the gate is closed, so no node group is rendered.
		renderCase("parameters-zero-nodes-before-the-node-group", obj{"nodes": obj{"count": 0}}, nil, []any{
			composed("kubernetesCluster"),
			expectXr(refs(6)),
		}),
		renderCase("parameters-zero-nodes-vpc-cni-not-ready", obj{"nodes": obj{"count": 0}}, []any{observeIn("vpc-cni-addon", "notReady")}, []any{
			composed("vpc-cni-addon"),
			expectXr(refs(7)),
		}),
	}
}
