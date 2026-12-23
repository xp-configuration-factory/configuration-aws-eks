package main

import (
	"k8s.io/utils/ptr"

	"github.com/crossplane/function-sdk-go/resource"

	iamv1beta1 "dev.upbound.io/models/io/upbound/m/aws/iam/v1beta1"
)

// The trust policies. Reformatting one changes the spec of every existing role.
const (
	controlPlaneTrustPolicy = `{
    "Version": "2012-10-17",
    "Statement": [
        {
            "Effect": "Allow",
            "Principal": {
                "Service": [
                    "eks.amazonaws.com"
                ]
            },
            "Action": [
                "sts:AssumeRole"
            ]
        }
    ]
  }
`

	nodeGroupTrustPolicy = `{
    "Version": "2012-10-17",
    "Statement": [
        {
            "Effect": "Allow",
            "Principal": {
                "Service": [
                    "ec2.amazonaws.com"
                ]
            },
            "Action": [
                "sts:AssumeRole"
            ]
        }
    ]
  }
`

	podIdentityTrustPolicy = `{
    "Version": "2012-10-17",
    "Statement": [
        {
            "Effect": "Allow",
            "Principal": {
                "Service": "pods.eks.amazonaws.com"
            },
            "Action": [
                "sts:AssumeRole",
                "sts:TagSession"
            ]
        }
    ]
}
`
)

// iamRole is an IAM role with AWS managed policies. label is the value of the
// role label that other resources select it by.
func iamRole(in *input, key resource.Name, nameSuffix, label, trustPolicy string, policyArns ...string) *iamv1beta1.Role {
	metadata := in.namedMetadata(key, nameSuffix)
	metadata.Labels = &map[string]string{roleLabel: label}
	return &iamv1beta1.Role{
		APIVersion: ptr.To(iamv1beta1.RoleAPIVersioniamAwsMUpboundIoV1Beta1),
		Kind:       ptr.To(iamv1beta1.RoleKindRole),
		Metadata:   metadata,
		Spec: &iamv1beta1.RoleSpec{
			ManagementPolicies: policies[iamv1beta1.RoleSpecManagementPoliciesItem](in.parameters),
			ProviderConfigRef:  providerConfigRef[iamv1beta1.RoleSpecProviderConfigRef](in.parameters),
			ForProvider: &iamv1beta1.RoleSpecForProvider{
				ForceDetachPolicies: ptr.To(true),
				Tags:                in.identityTags(key),
				ManagedPolicyArns:   &policyArns,
				AssumeRolePolicy:    ptr.To(trustPolicy),
			},
		},
	}
}
