package main

import (
	"k8s.io/utils/ptr"

	"github.com/crossplane/function-sdk-go/resource"

	helmv1beta1 "dev.upbound.io/models/io/crossplane/m/helm/v1beta1"
	kubernetesv1alpha1 "dev.upbound.io/models/io/crossplane/m/kubernetes/v1alpha1"
	metav1 "dev.upbound.io/models/io/k8s/meta/v1"
)

const kubeconfigKey = "kubeconfig"

// providerConfigs let other compositions deploy into the cluster. They are
// named after spec.parameters.id.
type providerConfigs struct{ noValidate }

func (providerConfigs) Build(in *input) (built, error) {
	resources, err := toComposedResources(map[resource.Name]any{
		keyProviderConfigHelm:       providerConfigHelm(in),
		keyProviderConfigKubernetes: providerConfigKubernetes(in),
	})
	// A ProviderConfig has no Ready condition that could be waited for.
	for _, r := range resources {
		r.Ready = resource.ReadyTrue
	}
	return built{resources: resources}, err
}

func providerConfigMetadata(in *input, key resource.Name) *metav1.ObjectMeta {
	m := in.metadata(key)
	m.Name = ptr.To(in.id)
	m.GenerateName = ptr.To(in.id + "-")
	return m
}

func providerConfigHelm(in *input) *helmv1beta1.ProviderConfig {
	return &helmv1beta1.ProviderConfig{
		APIVersion: ptr.To(helmv1beta1.ProviderConfigAPIVersionhelmMCrossplaneIoV1Beta1),
		Kind:       ptr.To(helmv1beta1.ProviderConfigKindProviderConfig),
		Metadata:   providerConfigMetadata(in, keyProviderConfigHelm),
		Spec: &helmv1beta1.ProviderConfigSpec{
			Credentials: &helmv1beta1.ProviderConfigSpecCredentials{
				Source: ptr.To(helmv1beta1.ProviderConfigSpecCredentialsSourceSecret),
				SecretRef: &helmv1beta1.ProviderConfigSpecCredentialsSecretRef{
					Name:      ptr.To(in.kubeconfigSecretName()),
					Namespace: ptr.To(in.namespace),
					Key:       ptr.To(kubeconfigKey),
				},
			},
		},
	}
}

func providerConfigKubernetes(in *input) *kubernetesv1alpha1.ProviderConfig {
	return &kubernetesv1alpha1.ProviderConfig{
		APIVersion: ptr.To(kubernetesv1alpha1.ProviderConfigAPIVersionkubernetesMCrossplaneIoV1Alpha1),
		Kind:       ptr.To(kubernetesv1alpha1.ProviderConfigKindProviderConfig),
		Metadata:   providerConfigMetadata(in, keyProviderConfigKubernetes),
		Spec: &kubernetesv1alpha1.ProviderConfigSpec{
			Credentials: &kubernetesv1alpha1.ProviderConfigSpecCredentials{
				Source: ptr.To(kubernetesv1alpha1.ProviderConfigSpecCredentialsSourceSecret),
				SecretRef: &kubernetesv1alpha1.ProviderConfigSpecCredentialsSecretRef{
					Name:      ptr.To(in.kubeconfigSecretName()),
					Namespace: ptr.To(in.namespace),
					Key:       ptr.To(kubeconfigKey),
				},
			},
		},
	}
}
