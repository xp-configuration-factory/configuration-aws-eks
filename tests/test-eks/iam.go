package main

// The access entry and the cluster-admin policy association of iam.principalArn.

import (
	metav1alpha1 "dev.upbound.io/models/io/upbound/dev/meta/v1alpha1"
	platformawsv1alpha1 "dev.upbound.io/models/io/upbound/platform/aws/v1alpha1"
)

func iamTests() []metav1alpha1.CompositionTest {
	const arn = "arn:12345678910-test"
	x := xr(
		accessConfig(platformawsv1alpha1.EKSSpecParametersAccessConfigAuthenticationModeAPIANDCONFIGMAP, true),
		principalArn(arn),
	)
	// The access entry waits for the cluster to be Ready, the policy association for the entry as well.
	readyCluster := observedReadyCluster()
	readyEntry := observed(accessEntry(meta("1a0d979a32b0482f0df23e1b0bbf7d1ffdf64fabbbf6d912bc958fbc2a9c937b", nil), arn),
		"configuration-aws-eks-accessentry", map[string]any{
			"atProvider": map[string]any{"id": "test-access-entry"},
			"conditions": readyConditions(),
		})
	return build([]testCase{{
		name:     "eks-iam",
		xr:       x,
		observed: []any{readyCluster, readyEntry},
		asserts: []any{
			x,
			accessEntry(
				meta("1a0d979a32b0482f0df23e1b0bbf7d1ffdf64fabbbf6d912bc958fbc2a9c937b", nil),
				arn,
			),
			accessPolicyAssociation(
				meta("39cd6d1ddf3182be30e9af47a93a461fd00b1d0682f933123334e54cd5456f7b", nil),
			),
		},
	}}, 60)
}
