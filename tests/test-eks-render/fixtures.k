"""
Shared fixtures of the render suite: the XR, the observed resources and the
expectations. Names that a dict key would shadow (`name`, `spec`, `id`, ...)
are never used for a variable or a lambda parameter: an unquoted key that
matches a name in scope resolves to its value.
"""

XR_NAME = "payments"
NS = "team-a"
ID = "shop"
REGION = "eu-central-1"
PRINCIPAL = "arn:aws:iam::123456789012:role/admin"
ACCESS_ENTRY = "378cb738bc725e0593cd1d7d93631305eacc3435bf02961b9ee07a6f9c6bed4f"
ACCESS_POLICY = "a7a214767b7c5b551ad0ad2452f1c1b63e7fb1960782f2c276100c902db45ae8"
SG_ID = "sg-0123456789abcdef0"

EKS_API = "eks.aws.m.upbound.io/v1beta1"
IAM_API = "iam.aws.m.upbound.io/v1beta1"
EC2_API = "ec2.aws.m.upbound.io/v1beta1"
HELM_API = "helm.m.crossplane.io/v1beta1"
K8S_API = "kubernetes.m.crossplane.io/v1alpha1"

# Every composition-resource-name the function can emit, with its type.
KINDS = {
    controlplaneRole = {apiVersion = IAM_API, kind = "Role"}
    kubernetesCluster = {apiVersion = EKS_API, kind = "Cluster"}
    clusterSecurityGroupImport = {apiVersion = EC2_API, kind = "SecurityGroup"}
    kubernetesClusterAuth = {apiVersion = EKS_API, kind = "ClusterAuth"}
    nodegroupRole = {apiVersion = IAM_API, kind = "Role"}
    nodeGroupPublic = {apiVersion = EKS_API, kind = "NodeGroup"}
    "vpc-cni-addon" = {apiVersion = EKS_API, kind = "Addon"}
    ebsCSIDriverRole = {apiVersion = IAM_API, kind = "Role"}
    ebsCSIDriverPodIdentityAssociation = {apiVersion = EKS_API, kind = "PodIdentityAssociation"}
    "aws-ebs-csi-driver-addon" = {apiVersion = EKS_API, kind = "Addon"}
    "eks-pod-identity-agent-addon" = {apiVersion = EKS_API, kind = "Addon"}
    "providerConfig-kubernetes" = {apiVersion = K8S_API, kind = "ProviderConfig"}
    "providerConfig-helm" = {apiVersion = HELM_API, kind = "ProviderConfig"}
    "${ACCESS_ENTRY}" = {apiVersion = EKS_API, kind = "AccessEntry"}
    "${ACCESS_POLICY}" = {apiVersion = EKS_API, kind = "AccessPolicyAssociation"}
}

# The 13 fixed names, then the two derived from iam.principalArn.
FIXED_KEYS = [k for k in KINDS if k not in [ACCESS_ENTRY, ACCESS_POLICY]]
ALL_KEYS = FIXED_KEYS + [ACCESS_ENTRY, ACCESS_POLICY]

# The resources every Usage protects, and the ProviderConfigs that use them.
USED = [
    "kubernetesCluster"
    "kubernetesClusterAuth"
    "nodeGroupPublic"
    "aws-ebs-csi-driver-addon"
    "ebsCSIDriverPodIdentityAssociation"
    "ebsCSIDriverRole"
    "eks-pod-identity-agent-addon"
]
USERS = ["providerConfig-helm", "providerConfig-kubernetes"]

# ---------------------------------------------------------------------------
# The XR

makeXr = lambda params: any = {} -> any {
    {
        apiVersion = "aws.platform.upbound.io/v1alpha1"
        kind = "EKS"
        metadata = {name = XR_NAME, namespace = NS}
        spec.parameters = {id = ID, region = REGION, nodes = {count = 3}} | params
    }
}

# ---------------------------------------------------------------------------
# Observed resources. A variant is one way a resource is, or is not, ready.

_cond = lambda ctype: str, state: str -> any {
    {type = ctype, status = state, reason = "Observed", lastTransitionTime = "2026-01-01T00:00:00Z"}
}

VARIANTS = {
    # every condition True and status.atProvider present: ready
    ready = {conditions = [_cond("Ready", "True"), _cond("Synced", "True")], atProvider = True}
    # Ready is False
    notReady = {conditions = [_cond("Ready", "False"), _cond("Synced", "True")], atProvider = True}
    # a third condition is False: all must be True
    notSynced = {conditions = [_cond("Ready", "True"), _cond("Synced", "True"), _cond("LastAsyncOperation", "False")], atProvider = True}
    # conditions all True, but no status.atProvider yet
    noAtProvider = {conditions = [_cond("Ready", "True"), _cond("Synced", "True")], atProvider = False}
    # status.atProvider present, no conditions at all
    noConditions = {conditions = [], atProvider = True}
}

mockName = lambda resKey: str -> str {
    "obs-" + resKey.lower()
}

observe = lambda resKey: str, st: str = "ready", atp: any = {}, mockedName: str = "" -> any {
    {
        apiVersion = KINDS[resKey].apiVersion
        kind = KINDS[resKey].kind
        metadata = {
            name = mockedName or mockName(resKey)
            namespace = NS
            annotations = {"crossplane.io/composition-resource-name" = resKey}
        }
        status = {
            if len(VARIANTS[st].conditions) > 0:
                conditions = VARIANTS[st].conditions
            if VARIANTS[st].atProvider:
                atProvider = atp or {id = "observed-" + resKey}
        }
    }
}

# A Usage as an earlier reconcile left it.
usageName = lambda used: str, user: str -> str {
    "usage-${used}-by-${user}"
}

observeUsage = lambda used: str, user: str -> any {
    {
        apiVersion = "protection.crossplane.io/v1beta1"
        kind = "Usage"
        metadata = {
            name = "obs-" + usageName(used, user).lower()
            namespace = NS
            annotations = {"crossplane.io/composition-resource-name" = usageName(used, user)}
        }
        spec.reason = "observed"
    }
}

# The ProviderConfigs only need to exist: Usages read their names.
observeUsers = lambda -> [any] {
    [observe(k, "noConditions") for k in USERS]
}

# ---------------------------------------------------------------------------
# Expectations

EXTERNAL_NAME = "crossplane.io/external-name"
NO_EXTERNAL_NAME = {"(annotations.\"crossplane.io/external-name\" == null)" = True}

composed = lambda resKey: str, extraMeta: any = {}, extraSpec: any = {} -> any {
    {
        apiVersion = KINDS[resKey].apiVersion
        kind = KINDS[resKey].kind
        metadata = {annotations = {"crossplane.io/composition-resource-name" = resKey}} | extraMeta
        if extraSpec:
            spec = extraSpec
    }
}

# No metadata.name set by the function: Crossplane names it after the XR.
GENERATED = {
    generateName = XR_NAME + "-"
    "(starts_with(name, '${XR_NAME}-'))" = True
}

# The XR itself, with extra expectations on spec.crossplane and status.
expectXr = lambda extra: any = {} -> any {
    {
        apiVersion = "aws.platform.upbound.io/v1alpha1"
        kind = "EKS"
        metadata = {name = XR_NAME, namespace = NS}
    } | extra
}

# The exact number of composed resources, and of Usages among them. The XR's
# resourceRefs is the one place a surplus resource, or a gate that closed,
# shows.
refCount = lambda total: int = -1, usages: int = -1 -> any {
    {
        spec.crossplane = {
            if total >= 0:
                "(length(resourceRefs))" = total
            if usages >= 0:
                "(length(resourceRefs[?kind == 'Usage']))" = usages
        }
    }
}

compositionTest = lambda testName: str, params: any, observed: [any], expected: [any] -> any {
    {
        apiVersion = "meta.dev.upbound.io/v1alpha1"
        kind = "CompositionTest"
        metadata.name = testName
        spec = {
            compositionPath = "apis/eks/composition.yaml"
            xrdPath = "apis/eks/definition.yaml"
            timeoutSeconds = 120
            validate = False
            xr = makeXr(params)
            if len(observed) > 0:
                observedResources = observed
            assertResources = expected
        }
    }
}
