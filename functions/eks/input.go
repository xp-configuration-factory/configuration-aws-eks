package main

import (
	"fmt"
	"strings"

	"github.com/crossplane/function-sdk-go/errors"
	fnv1 "github.com/crossplane/function-sdk-go/proto/v1"
	"github.com/crossplane/function-sdk-go/request"
	"github.com/crossplane/function-sdk-go/resource"

	platformawsv1alpha1 "dev.upbound.io/models/io/upbound/platform/aws/v1alpha1"
)

// input is everything a run needs, read once from the request and never
// changed.
type input struct {
	*parameters

	namespace string // the XR's
	observed  map[resource.Name]resource.ObservedComposed

	// ready holds the observed resources that others may build on.
	ready map[resource.Name]bool

	// clusterSecurityGroupID is empty until EKS has created the group.
	clusterSecurityGroupID string
}

func newInput(req *fnv1.RunFunctionRequest) (*input, error) {
	oxr, err := request.GetObservedCompositeResource(req)
	if err != nil {
		return nil, errors.Wrap(err, "cannot get observed composite resource")
	}
	var xr platformawsv1alpha1.EKS
	if err := convertViaJSON(&xr, oxr.Resource); err != nil {
		return nil, errors.Wrap(err, "cannot convert composite resource")
	}
	p, err := parseParameters(&xr)
	if err != nil {
		return nil, err
	}
	observed, err := request.GetObservedComposedResources(req)
	if err != nil {
		return nil, errors.Wrap(err, "cannot get observed composed resources")
	}

	in := &input{
		parameters: p,
		namespace:  oxr.Resource.GetNamespace(),
		observed:   observed,
		ready:      map[resource.Name]bool{},
	}
	for name, o := range observed {
		in.ready[name] = isReady(o)
	}
	in.clusterSecurityGroupID = in.observedString(keyCluster, "status.atProvider.vpcConfig.clusterSecurityGroupId")
	return in, nil
}

func (in *input) exists(name resource.Name) bool {
	_, ok := in.observed[name]
	return ok
}

// createAfter reports whether to compose a resource that is created only once
// others are ready. Once it exists it stays: a resource missing from the
// desired state is deleted, whatever made the others unready.
func (in *input) createAfter(name resource.Name, others ...resource.Name) bool {
	if in.exists(name) {
		return true
	}
	for _, o := range others {
		if !in.ready[o] {
			return false
		}
	}
	return true
}

// waitsFor is the message of a closed gate: what the resource waits for.
func waitsFor(name resource.Name, others ...resource.Name) string {
	var names []string
	for _, o := range others {
		names = append(names, string(o))
	}
	return fmt.Sprintf("%s is composed once %s is ready", name, strings.Join(names, " and "))
}

// observedString is empty when the resource or the field isn't there.
func (in *input) observedString(name resource.Name, path string) string {
	if !in.exists(name) {
		return ""
	}
	s, _ := in.observed[name].Resource.GetString(path)
	return s
}

// isReady reports whether every condition is True and the provider has reported
// the state of the resource.
func isReady(o resource.ObservedComposed) bool {
	if _, err := o.Resource.GetValue("status.atProvider"); err != nil {
		return false
	}
	v, err := o.Resource.GetValue("status.conditions")
	if err != nil {
		return false
	}
	conditions, _ := v.([]any)
	for _, c := range conditions {
		if m, _ := c.(map[string]any); m["status"] != "True" {
			return false
		}
	}
	return len(conditions) > 0
}
