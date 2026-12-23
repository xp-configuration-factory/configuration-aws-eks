"""
Deletion ordering: 7 resources, each used by both ProviderConfigs, 14 Usages.
A Usage is composed once the used resource is ready, and kept while it exists.
"""

import fixtures as f

_use_reason = lambda used: str, user: str -> str {
    "${used} must stay until every in-cluster resource using ${user} is deleted"
}

# The Usage as the function writes it: the observed names on both sides, and
# no name of its own unless an earlier reconcile left one.
_use_usage = lambda used: str, user: str, kept: bool = False -> any {
    {
        apiVersion = "protection.crossplane.io/v1beta1"
        kind = "Usage"
        metadata = {
            annotations = {"crossplane.io/composition-resource-name" = f.usageName(used, user)}
            namespace = f.NS
        } | f.NO_EXTERNAL_NAME | ({name = f.observeUsage(used, user).metadata.name} if kept else f.GENERATED)
        spec = {
            replayDeletion = True
            reason = _use_reason(used, user)
            "of" = {
                apiVersion = f.KINDS[used].apiVersion
                kind = f.KINDS[used].kind
                resourceRef = {name = f.mockName(used)}
            }
            "by" = {
                apiVersion = f.KINDS[user].apiVersion
                kind = f.KINDS[user].kind
                resourceRef = {name = f.mockName(user)}
            }
        }
    }
}

_use_usages = lambda used: [str], users: [str] = f.USERS, kept: [str] = [] -> [any] {
    [_use_usage(u, b, u in kept) for u in used for b in users]
}

_use_count = lambda n: int -> any {
    f.expectXr(f.refCount(-1, n))
}

_use_unready = ["notReady", "noAtProvider", "noConditions"]

_use_observeUsed = lambda notReady: [str] = [], st: str = "notReady" -> [any] {
    [f.observe(u, st if u in notReady else "ready") for u in f.USED]
}

_use_perUsed = [
    t for i, u in f.USED for t in [
        # Not ready and no Usage yet: the two Usages of this resource wait.
        f.compositionTest("usages-wait-for-${u.lower()}", {}, _use_observeUsed([u], _use_unready[i % 3]) + f.observeUsers(), _use_usages([k for k in f.USED if k != u]) + [_use_count(12)])
        # Not ready but its Usages exist: they stay.
        f.compositionTest("usages-stay-with-${u.lower()}", {}, _use_observeUsed([u], _use_unready[i % 3]) + f.observeUsers() + [f.observeUsage(u, b) for b in f.USERS], _use_usages([k for k in f.USED if k != u]) + _use_usages([u], f.USERS, [u]) + [_use_count(14)])
    ]
]

usagesCases = [
    f.compositionTest("usages-every-used-resource-by-both-provider-configs", {}, _use_observeUsed() + f.observeUsers(), _use_usages(f.USED) + [_use_count(14)])
    f.compositionTest("usages-stay-while-every-used-resource-is-not-ready", {}, _use_observeUsed(f.USED) + f.observeUsers() + [f.observeUsage(u, b) for u in f.USED for b in f.USERS], _use_usages(f.USED, f.USERS, f.USED) + [_use_count(14)])
    # A Usage needs both sides observed.
    f.compositionTest("usages-only-helm-provider-config", {}, _use_observeUsed() + [f.observe("providerConfig-helm", "noConditions")], _use_usages(f.USED, ["providerConfig-helm"]) + [_use_count(7)])
    f.compositionTest("usages-only-kubernetes-provider-config", {}, _use_observeUsed() + [f.observe("providerConfig-kubernetes", "noConditions")], _use_usages(f.USED, ["providerConfig-kubernetes"]) + [_use_count(7)])
    f.compositionTest("usages-no-provider-config", {}, _use_observeUsed(), [_use_count(0)])
    f.compositionTest("usages-used-resource-not-observed", {}, [f.observe(u) for u in f.USED if u != "nodeGroupPublic"] + f.observeUsers(), _use_usages([u for u in f.USED if u != "nodeGroupPublic"]) + [_use_count(12)])
] + _use_perUsed
