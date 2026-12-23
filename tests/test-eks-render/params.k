"""
Everything the function reads comes from the XR's spec.parameters, completed
with the XRD's defaults: the pipeline has no step that puts them in the
context. A render with nothing but the required parameters shows the defaults,
one with every parameter set to its own value shows each pass through.
"""

import fixtures as f

_par_OPEN = [
    f.observe("kubernetesCluster", "ready", {vpcConfig = {clusterSecurityGroupId = f.SG_ID}})
    f.observe("kubernetesClusterAuth")
    f.observe("vpc-cni-addon")
]

_par_tags = lambda resKey: str -> any {
    {"upbound.io/ctp-id" = f.ID, "upbound.io/ctp-resource" = resKey}
}

# Rendered by every managed resource but ClusterAuth, which pins its policies.
_par_common = lambda ref: str, policies: [str] -> any {
    {
        managementPolicies = policies
        providerConfigRef = {kind = "ProviderConfig", name = ref}
    }
}

_par_matchControllerRef = {matchControllerRef = True}

_par_secret = {
    secretRef = {name = f.ID + "-ekscluster", namespace = f.NS, key = "kubeconfig"}
    source = "Secret"
}

paramsCases = [
    # Only what the XRD requires: its defaults reach the render.
    f.compositionTest("parameters-defaults", {}, [f.observe("vpc-cni-addon")], [
        f.expectXr({
            spec.parameters = {
                id = f.ID
                region = f.REGION
                version = "1.34"
                naming = "Generated"
                providerConfigName = "default"
                accessConfig = {authenticationMode = "CONFIG_MAP", bootstrapClusterCreatorAdminPermissions = True}
                nodes = {count = 3, instanceType = "t3.small"}
            }
        })
        f.composed("kubernetesCluster", {}, _par_common("default", ["*"]) | {
            forProvider = {
                region = f.REGION
                version = "1.34"
                tags = _par_tags("kubernetesCluster")
                accessConfig = {authenticationMode = "CONFIG_MAP", bootstrapClusterCreatorAdminPermissions = True}
            }
        })
        f.composed("nodeGroupPublic", {}, _par_common("default", ["*"]) | {
            initProvider.scalingConfig.desiredSize = 3
            forProvider = {
                region = f.REGION
                instanceTypes = ["t3.small"]
                scalingConfig = {maxSize = 100, minSize = 1}
            }
        })
        f.composed("controlplaneRole", {}, _par_common("default", ["*"]))
        f.composed("nodegroupRole", {}, _par_common("default", ["*"]))
        f.composed("ebsCSIDriverRole", {}, _par_common("default", ["*"]))
        f.composed("ebsCSIDriverPodIdentityAssociation", {}, _par_common("default", ["*"]))
    ])
    # Every parameter at a value of its own.
    f.compositionTest("parameters-all-set", {
        version = "1.31"
        providerConfigName = "aws-shop"
        managementPolicies = ["Create", "Observe", "Update", "LateInitialize"]
        accessConfig = {authenticationMode = "API", bootstrapClusterCreatorAdminPermissions = False}
        nodes = {count = 7, instanceType = "m5.xlarge"}
        iam = {principalArn = f.PRINCIPAL}
    }, _par_OPEN, [
        f.composed("kubernetesCluster", {}, _par_common("aws-shop", ["Create", "Observe", "Update", "LateInitialize"]) | {
            forProvider = {
                region = f.REGION
                version = "1.31"
                tags = _par_tags("kubernetesCluster")
                accessConfig = {authenticationMode = "API", bootstrapClusterCreatorAdminPermissions = False}
                vpcConfig.subnetIdSelector.matchLabels = {
                    "networks.aws.platform.upbound.io/network-id" = f.ID
                    access = "public"
                }
            }
        })
        f.composed("nodeGroupPublic", {}, _par_common("aws-shop", ["Create", "Observe", "Update", "LateInitialize"]) | {
            initProvider.scalingConfig.desiredSize = 7
            forProvider = {
                region = f.REGION
                instanceTypes = ["m5.xlarge"]
                tags = _par_tags("nodeGroupPublic")
                subnetIdSelector.matchLabels = {
                    "networks.aws.platform.upbound.io/network-id" = f.ID
                    access = "public"
                }
            }
        })
        f.composed("controlplaneRole", {}, _par_common("aws-shop", ["Create", "Observe", "Update", "LateInitialize"]) | {forProvider.tags = _par_tags("controlplaneRole")})
        f.composed("nodegroupRole", {}, _par_common("aws-shop", ["Create", "Observe", "Update", "LateInitialize"]) | {forProvider.tags = _par_tags("nodegroupRole")})
        f.composed("ebsCSIDriverRole", {}, _par_common("aws-shop", ["Create", "Observe", "Update", "LateInitialize"]) | {forProvider.tags = _par_tags("ebsCSIDriverRole")})
        f.composed("ebsCSIDriverPodIdentityAssociation", {}, _par_common("aws-shop", ["Create", "Observe", "Update", "LateInitialize"]) | {
            forProvider = {region = f.REGION, tags = _par_tags("ebsCSIDriverPodIdentityAssociation")}
        })
        f.composed("clusterSecurityGroupImport", {}, _par_common("aws-shop", ["Create", "Observe", "Update", "LateInitialize"]) | {
            forProvider = {region = f.REGION, tags = {"eks.aws.platform.upbound.io/discovery" = f.ID}}
        })
        # ClusterAuth pins the default policies whatever is asked.
        f.composed("kubernetesClusterAuth", {}, _par_common("aws-shop", ["*"]) | {
            forProvider.region = f.REGION
            writeConnectionSecretToRef.name = f.ID + "-ekscluster"
        })
        f.composed("vpc-cni-addon", {}, _par_common("aws-shop", ["Create", "Observe", "Update", "LateInitialize"]) | {forProvider.region = f.REGION})
        f.composed(f.ACCESS_ENTRY, {}, _par_common("aws-shop", ["Create", "Observe", "Update", "LateInitialize"]) | {
            forProvider = {region = f.REGION, principalArn = f.PRINCIPAL}
        })
        f.composed(f.ACCESS_POLICY, {}, _par_common("aws-shop", ["Create", "Observe", "Update", "LateInitialize"]) | {forProvider.region = f.REGION})
        # The ProviderConfigs of the new cluster read its kubeconfig, in the XR's namespace.
        f.composed("providerConfig-kubernetes", {name = f.ID}, {credentials = _par_secret})
        f.composed("providerConfig-helm", {name = f.ID}, {credentials = _par_secret})
    ])
    # An empty ProviderConfig name leaves the reference out, an empty policy list means the default.
    f.compositionTest("parameters-empty-provider-config-and-policies", {providerConfigName = "", managementPolicies = []}, [], [
        f.composed("kubernetesCluster", {}, {"(providerConfigRef == null)" = True, managementPolicies = ["*"]})
        f.composed("controlplaneRole", {}, {"(providerConfigRef == null)" = True, managementPolicies = ["*"]})
    ])
    # No node is requested: the gate is closed, so no node group is rendered.
    f.compositionTest("parameters-zero-nodes-before-the-node-group", {nodes = {count = 0}}, [], [
        f.composed("kubernetesCluster")
        f.expectXr(f.refCount(7))
    ])
    f.compositionTest("parameters-zero-nodes-vpc-cni-not-ready", {nodes = {count = 0}}, [f.observe("vpc-cni-addon", "notReady")], [
        f.composed("vpc-cni-addon")
        f.expectXr(f.refCount(8))
    ])
]
