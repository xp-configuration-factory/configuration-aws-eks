"""
Each gate is `ready(opener) or exists(resource)`. A resource whose opener is
not ready is composed only while it is observed; once it is not composed,
Crossplane deletes it. Every case here observes an opener that is not ready
(a condition False, or no status.atProvider), the resources behind it, and
asserts the composed resources and their exact number.
"""

import fixtures as f

_gate_unready = ["notReady", "noAtProvider"]

_gate_observeAll = lambda keys: [str], st: str -> [any] {
    [f.observe(k, st) for k in keys]
}

_gate_composedAll = lambda keys: [str] -> [any] {
    [f.composed(k) for k in keys]
}

# Everything that sits behind kubernetesClusterAuth, in the order of the gates.
_gate_behind = [
    "kubernetesClusterAuth"
    "vpc-cni-addon"
    "nodeGroupPublic"
    "aws-ebs-csi-driver-addon"
    "eks-pod-identity-agent-addon"
]

_gate_sgId = {vpcConfig = {clusterSecurityGroupId = f.SG_ID}}

# The opener is not ready and everything behind its gate is observed, not ready
# either: all of it stays composed (the base seven plus what is observed).
_gate_kept = lambda st: str -> [any] {
    [
        f.compositionTest("gate-cluster-auth-kept-${st}", {}, _gate_observeAll(["kubernetesCluster"] + _gate_behind, st), _gate_composedAll(_gate_behind) + [
            f.expectXr(f.refCount(12))
        ])
        f.compositionTest("gate-vpc-cni-kept-${st}", {}, _gate_observeAll(_gate_behind, st), _gate_composedAll(_gate_behind) + [
            f.expectXr(f.refCount(12))
        ])
        f.compositionTest("gate-node-group-kept-${st}", {}, _gate_observeAll(_gate_behind[1:], st), _gate_composedAll(_gate_behind[1:]) + [
            f.expectXr(f.refCount(11))
        ])
        # The EBS driver needs the association and the node group: each one not ready on its own.
        f.compositionTest("gate-ebs-driver-kept-association-${st}", {}, [
            f.observe("ebsCSIDriverPodIdentityAssociation", st)
            f.observe("nodeGroupPublic")
            f.observe("aws-ebs-csi-driver-addon", st)
        ], _gate_composedAll(["nodeGroupPublic", "aws-ebs-csi-driver-addon"]) + [
            f.expectXr(f.refCount(10))
        ])
        f.compositionTest("gate-ebs-driver-kept-node-group-${st}", {}, [
            f.observe("ebsCSIDriverPodIdentityAssociation")
            f.observe("nodeGroupPublic", st)
            f.observe("aws-ebs-csi-driver-addon", st)
        ], _gate_composedAll(["nodeGroupPublic", "aws-ebs-csi-driver-addon"]) + [
            f.expectXr(f.refCount(9))
        ])
        f.compositionTest("gate-pod-identity-agent-kept-${st}", {}, _gate_observeAll(["nodeGroupPublic", "eks-pod-identity-agent-addon"], st), _gate_composedAll(["nodeGroupPublic", "eks-pod-identity-agent-addon"]) + [
            f.expectXr(f.refCount(9))
        ])
    ]
}

# The opener is not ready and nothing behind it is observed: the gate stays closed.
_gate_closed = lambda st: str -> [any] {
    [
        f.compositionTest("gate-cluster-auth-closed-${st}", {}, [f.observe("kubernetesCluster", st)], [
            f.expectXr(f.refCount(7))
        ])
        f.compositionTest("gate-vpc-cni-closed-${st}", {}, [f.observe("kubernetesClusterAuth", st)], [
            f.composed("kubernetesClusterAuth")
            f.expectXr(f.refCount(8))
        ])
        f.compositionTest("gate-node-group-closed-${st}", {}, [f.observe("vpc-cni-addon", st)], [
            f.composed("vpc-cni-addon")
            f.expectXr(f.refCount(8))
        ])
        f.compositionTest("gate-ebs-driver-closed-node-group-${st}", {}, [
            f.observe("ebsCSIDriverPodIdentityAssociation")
            f.observe("nodeGroupPublic", st)
        ], [
            f.composed("nodeGroupPublic")
            f.expectXr(f.refCount(8))
        ])
        f.compositionTest("gate-ebs-driver-closed-association-${st}", {}, [
            f.observe("ebsCSIDriverPodIdentityAssociation", st)
            f.observe("nodeGroupPublic")
        ], [
            f.composed("nodeGroupPublic")
            f.composed("eks-pod-identity-agent-addon")
            f.expectXr(f.refCount(9))
        ])
    ]
}

# Every kind of not ready, on every gate at once.
_gate_everyGateKept = lambda st: str -> [any] {
    [
        f.compositionTest("gate-all-kept-${st}", {}, _gate_observeAll(["kubernetesCluster", "ebsCSIDriverPodIdentityAssociation"] + _gate_behind, st), _gate_composedAll(_gate_behind) + [
            f.expectXr(f.refCount(12))
        ])
    ]
}

_gate_securityGroup = [
    # The security group is not gated on readiness: the id is enough.
    f.compositionTest("gate-security-group-opens-on-id-not-readiness", {}, [f.observe("kubernetesCluster", "notReady", _gate_sgId)], [
        f.composed("clusterSecurityGroupImport", {annotations = {"${f.EXTERNAL_NAME}" = f.SG_ID}})
        f.expectXr(f.refCount(8))
    ])
    # An existing security group does not keep it once the id is gone.
    f.compositionTest("gate-security-group-closed-id-gone", {}, [
        f.observe("kubernetesCluster", "ready", {vpcConfig = {}})
        f.observe("clusterSecurityGroupImport")
    ], [
        f.composed("kubernetesClusterAuth")
        f.expectXr(f.refCount(8))
    ])
    f.compositionTest("gate-security-group-closed-no-cluster", {}, [f.observe("clusterSecurityGroupImport")], [
        f.expectXr(f.refCount(7))
    ])
    f.compositionTest("gate-security-group-kept-while-id-reported", {}, [
        f.observe("kubernetesCluster", "ready", _gate_sgId)
        f.observe("clusterSecurityGroupImport")
    ], [
        f.composed("clusterSecurityGroupImport", {annotations = {"${f.EXTERNAL_NAME}" = f.SG_ID}})
        f.expectXr(f.refCount(9))
    ])
]

gatesCases = [t for st in _gate_unready for t in _gate_kept(st) + _gate_closed(st)] + _gate_everyGateKept("notSynced") + _gate_everyGateKept("noConditions") + _gate_securityGroup
