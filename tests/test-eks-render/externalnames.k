"""
A key of spec.parameters.externalNames sets crossplane.io/external-name on that
composed resource and on no other. The two sha256 keys exist only for the
iam.principalArn they are derived from. The cluster security group always takes
the id the observed cluster reports.
"""

import fixtures as f

# Everything open: a ready cluster that reports its security group, and every
# gated resource observed.
_ext_open = [
    f.observe("kubernetesCluster", "ready", {vpcConfig = {clusterSecurityGroupId = f.SG_ID}})
] + [
    f.observe(k) for k in [
        "kubernetesClusterAuth"
        "vpc-cni-addon"
        "nodeGroupPublic"
        "ebsCSIDriverPodIdentityAssociation"
        "aws-ebs-csi-driver-addon"
        "eks-pod-identity-agent-addon"
    ]
]

_ext_extName = lambda i: int -> str {
    "adopted-${i}"
}

_ext_expected = lambda keys: [str] -> [any] {
    [
        f.composed(k, {annotations = {"${f.EXTERNAL_NAME}" = f.SG_ID if k == "clusterSecurityGroupImport" else _ext_extName(i)}} if (k in keys or k == "clusterSecurityGroupImport") else f.NO_EXTERNAL_NAME)
        for i, k in f.ALL_KEYS
    ]
}

_ext_case = lambda caseName: str, keys: [str] -> any {
    f.compositionTest(caseName, {
        iam = {principalArn = f.PRINCIPAL}
        externalNames = {k: _ext_extName(i) for i, k in f.ALL_KEYS if k in keys}
    }, _ext_open, _ext_expected(keys))
}

externalnamesCases = [
    _ext_case("external-names-every-key", f.ALL_KEYS)
    _ext_case("external-names-odd-keys", [k for i, k in f.ALL_KEYS if i % 2 == 1])
    _ext_case("external-names-even-keys", [k for i, k in f.ALL_KEYS if i % 2 == 0])
]
