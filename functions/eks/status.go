package main

import "github.com/crossplane/function-sdk-go/resource"

// statusOf is the XR's status by field path. Other configurations read the
// cluster's name, ARN and OIDC issuer and the running instance type from it
// instead of observing the AWS resources themselves.
func statusOf(in *input) map[string]any {
	s := map[string]any{
		"status.eks.clusterName":            nil,
		"status.eks.oidcIssuerUrl":          in.observedString(keyCluster, "status.atProvider.identity[0].oidc[0].issuer"),
		"status.eks.nodeGroup.instanceType": in.observedString(keyNodeGroup, "status.atProvider.instanceTypes[0]"),
	}
	if in.exists(keyCluster) {
		s["status.eks.clusterName"] = in.observed[keyCluster].Resource.GetName()
	}
	setARN(s, "status.eks.clusterArn", in, keyCluster)
	setARN(s, "status.eks.nodeGroupArn", in, keyNodeGroup)
	return s
}

// setARN sets the ARN the provider reports. It is null until the provider has
// reported anything, and left out when what it reports has no ARN.
func setARN(s map[string]any, path string, in *input, name resource.Name) {
	var reported map[string]any
	if in.exists(name) {
		// An absent field leaves reported empty.
		_ = in.observed[name].Resource.GetValueInto("status.atProvider", &reported)
	}
	if arn, ok := reported["arn"]; ok {
		s[path] = arn
	} else if len(reported) == 0 {
		s[path] = nil
	}
}
