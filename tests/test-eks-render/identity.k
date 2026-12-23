"""
Identity of every composed resource: its composition-resource-name, the
metadata.name the function sets (naming Deterministic) or leaves to Crossplane
(Generated), and the external-name it sets or leaves out.
"""

import fixtures as f

_id_withPrincipal = {iam = {principalArn = f.PRINCIPAL}}

# Unnamed by the function: Crossplane names it after the XR, and no external-name.
_id_unnamed = lambda resKey: str -> any {
    f.composed(resKey, f.GENERATED | f.NO_EXTERNAL_NAME)
}

# The ProviderConfigs are named after the id, whatever the naming mode.
_id_providerConfigs = [
    f.composed(k, {name = f.ID, generateName = f.ID + "-"} | f.NO_EXTERNAL_NAME)
    for k in f.USERS
]

_id_firstRender = [
    "controlplaneRole"
    "kubernetesCluster"
    "nodegroupRole"
    "ebsCSIDriverRole"
    "ebsCSIDriverPodIdentityAssociation"
    f.ACCESS_ENTRY
    f.ACCESS_POLICY
]

_id_named = lambda resKey: str, stable: str -> any {
    f.composed(resKey, {name = stable} | f.NO_EXTERNAL_NAME)
}

_id_deterministicFirstRender = [
    _id_named("controlplaneRole", f.ID + "-eks-controlplane")
    _id_named("kubernetesCluster", f.ID + "-eks")
    _id_named("nodegroupRole", f.ID + "-eks-nodegroup")
    _id_named("ebsCSIDriverRole", f.ID + "-ebs-csi")
    _id_unnamed("ebsCSIDriverPodIdentityAssociation")
    _id_unnamed(f.ACCESS_ENTRY)
    _id_unnamed(f.ACCESS_POLICY)
]

# A cluster that reports its security group, and one that does not.
_id_cluster = f.observe("kubernetesCluster", "ready")
_id_clusterWithSg = f.observe("kubernetesCluster", "ready", {vpcConfig = {clusterSecurityGroupId = f.SG_ID}})

# The resources that open one by one as the observed ones become ready.
_id_securityGroup = f.composed("clusterSecurityGroupImport", f.GENERATED | {annotations = {"${f.EXTERNAL_NAME}" = f.SG_ID}})

identityCases = [
    f.compositionTest("identity-generated-names", _id_withPrincipal, [], [_id_unnamed(k) for k in _id_firstRender] + _id_providerConfigs + [
        f.expectXr(f.refCount(9))
    ])
    f.compositionTest("identity-deterministic-names", {naming = "Deterministic"} | _id_withPrincipal, [], _id_deterministicFirstRender + _id_providerConfigs + [
        f.expectXr(f.refCount(9))
    ])
    # The node group is named {id}-ng-public once its gate opens.
    f.compositionTest("identity-deterministic-node-group", {naming = "Deterministic"}, [f.observe("vpc-cni-addon")], [
        _id_named("nodeGroupPublic", f.ID + "-ng-public")
        _id_unnamed("kubernetesCluster") | {metadata = {"(name == 'shop-eks')" = True}}
        f.expectXr(f.refCount(9))
    ])
    f.compositionTest("identity-generated-node-group", {}, [f.observe("vpc-cni-addon")], [
        _id_unnamed("nodeGroupPublic")
        f.expectXr(f.refCount(9))
    ])
    # Each gate that opens composes a resource Crossplane names itself.
    f.compositionTest("identity-cluster-ready-with-security-group", {}, [_id_clusterWithSg], [
        _id_unnamed("kubernetesClusterAuth")
        _id_securityGroup
        f.expectXr(f.refCount(9))
    ])
    f.compositionTest("identity-cluster-ready", {}, [_id_cluster], [
        _id_unnamed("kubernetesClusterAuth")
        f.expectXr(f.refCount(8))
    ])
    f.compositionTest("identity-cluster-auth-ready", {}, [_id_cluster, f.observe("kubernetesClusterAuth")], [
        _id_unnamed("vpc-cni-addon")
        f.expectXr(f.refCount(9))
    ])
    f.compositionTest("identity-vpc-cni-ready", {}, [_id_cluster, f.observe("kubernetesClusterAuth"), f.observe("vpc-cni-addon")], [
        _id_unnamed("nodeGroupPublic")
        f.expectXr(f.refCount(10))
    ])
    f.compositionTest("identity-pod-identity-and-node-group-ready", {}, [
        _id_cluster
        f.observe("kubernetesClusterAuth")
        f.observe("vpc-cni-addon")
        f.observe("nodeGroupPublic")
        f.observe("ebsCSIDriverPodIdentityAssociation")
    ], [
        _id_unnamed("aws-ebs-csi-driver-addon")
        _id_unnamed("eks-pod-identity-agent-addon")
        f.expectXr(f.refCount(12))
    ])
    # The pod identity agent only needs the node group, the EBS driver also the association.
    f.compositionTest("identity-node-group-ready", {}, [f.observe("nodeGroupPublic")], [
        _id_unnamed("eks-pod-identity-agent-addon")
        f.expectXr(f.refCount(9))
    ])
    f.compositionTest("identity-pod-identity-association-ready", {}, [f.observe("ebsCSIDriverPodIdentityAssociation")], [
        f.expectXr(f.refCount(7))
    ])
]
