"""
status.eks on the XR: clusterName, clusterArn, oidcIssuerUrl, nodeGroupArn and
nodeGroup.instanceType, read from the observed Cluster and NodeGroup, each with
a value and with its absence. Absent is null, except the two strings that fall
back to "".
"""

import fixtures as f

_st_CLUSTER = "payments-cluster-observed"
_st_NODE_GROUP = "payments-nodegroup-observed"
_st_CLUSTER_ARN = "arn:aws:eks:eu-central-1:123456789012:cluster/payments-cluster"
_st_NODE_GROUP_ARN = "arn:aws:eks:eu-central-1:123456789012:nodegroup/payments-cluster/payments-ng/0a1b2c3d"
_st_ISSUER = "https://oidc.eks.eu-central-1.amazonaws.com/id/AAAA1111"


# What status.eks holds with no observed Cluster and NodeGroup.
_st_absent = {
    "(clusterName == null)" = True
    "(clusterArn == null)" = True
    oidcIssuerUrl = ""
    "(nodeGroupArn == null)" = True
    nodeGroup.instanceType = ""
}

_st_status = lambda eks: any -> any {
    f.expectXr({status.eks = eks})
}

_st_cluster = lambda atp: any, st: str = "ready" -> any {
    f.observe("kubernetesCluster", st, atp, _st_CLUSTER)
}

_st_nodeGroup = lambda atp: any, st: str = "ready" -> any {
    f.observe("nodeGroupPublic", st, atp, _st_NODE_GROUP)
}

statusCases = [
    f.compositionTest("status-nothing-observed", {}, [], [_st_status(_st_absent)])
    f.compositionTest("status-every-field", {}, [
        # The first identity entry, and its first oidc entry, win.
        _st_cluster({
            arn = _st_CLUSTER_ARN
            identity = [
                {oidc = [{issuer = _st_ISSUER}, {issuer = "https://oidc.example/id/BBBB2222"}]}
                {oidc = [{issuer = "https://oidc.example/id/CCCC3333"}]}
            ]
        })
        # The first instance type wins.
        _st_nodeGroup({arn = _st_NODE_GROUP_ARN, instanceTypes = ["m5.xlarge", "m6i.large"]})
    ], [_st_status({
        clusterName = _st_CLUSTER
        clusterArn = _st_CLUSTER_ARN
        oidcIssuerUrl = _st_ISSUER
        nodeGroupArn = _st_NODE_GROUP_ARN
        nodeGroup.instanceType = "m5.xlarge"
    })])
    # Observed, with nothing in status.atProvider yet: only the name.
    f.compositionTest("status-observed-without-at-provider", {}, [
        f.observe("kubernetesCluster", "noAtProvider", {}, _st_CLUSTER)
        f.observe("nodeGroupPublic", "noAtProvider", {}, _st_NODE_GROUP)
    ], [_st_status({
        clusterName = _st_CLUSTER
        "(clusterArn == null)" = True
        oidcIssuerUrl = ""
        "(nodeGroupArn == null)" = True
        nodeGroup.instanceType = ""
    })])
    # An atProvider without the fields.
    f.compositionTest("status-at-provider-without-fields", {}, [
        _st_cluster({id = "payments-cluster"})
        _st_nodeGroup({id = "payments-ng"})
    ], [_st_status({
        clusterName = _st_CLUSTER
        "(clusterArn == null)" = True
        oidcIssuerUrl = ""
        "(nodeGroupArn == null)" = True
        nodeGroup.instanceType = ""
    })])
    f.compositionTest("status-empty-identity-and-instance-types", {}, [
        _st_cluster({arn = _st_CLUSTER_ARN, identity = []})
        _st_nodeGroup({arn = _st_NODE_GROUP_ARN, instanceTypes = []})
    ], [_st_status({
        clusterName = _st_CLUSTER
        clusterArn = _st_CLUSTER_ARN
        oidcIssuerUrl = ""
        nodeGroupArn = _st_NODE_GROUP_ARN
        nodeGroup.instanceType = ""
    })])
    f.compositionTest("status-identity-without-oidc", {}, [
        _st_cluster({arn = _st_CLUSTER_ARN, identity = [{oidc = []}]})
    ], [_st_status({clusterArn = _st_CLUSTER_ARN, oidcIssuerUrl = ""})])
    f.compositionTest("status-oidc-without-issuer", {}, [
        _st_cluster({arn = _st_CLUSTER_ARN, identity = [{oidc = [{}]}]})
    ], [_st_status({clusterArn = _st_CLUSTER_ARN, oidcIssuerUrl = ""})])
    f.compositionTest("status-single-instance-type", {}, [
        _st_nodeGroup({arn = _st_NODE_GROUP_ARN, instanceTypes = ["c7g.2xlarge"]})
    ], [_st_status({nodeGroupArn = _st_NODE_GROUP_ARN, nodeGroup.instanceType = "c7g.2xlarge"})])
    # The values are read whatever the readiness of what is observed.
    f.compositionTest("status-read-from-resources-that-are-not-ready", {}, [
        _st_cluster({arn = _st_CLUSTER_ARN, identity = [{oidc = [{issuer = _st_ISSUER}]}]}, "notReady")
        _st_nodeGroup({arn = _st_NODE_GROUP_ARN, instanceTypes = ["m5.xlarge"]}, "notReady")
    ], [_st_status({
        clusterName = _st_CLUSTER
        clusterArn = _st_CLUSTER_ARN
        oidcIssuerUrl = _st_ISSUER
        nodeGroupArn = _st_NODE_GROUP_ARN
        nodeGroup.instanceType = "m5.xlarge"
    })])
]
