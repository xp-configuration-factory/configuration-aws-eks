package main

import metav1alpha1 "dev.upbound.io/models/io/upbound/dev/meta/v1alpha1"

// renderTests pins what the function renders, from the outside: the identity of every composed resource, each gate with
// the resources behind it observed, every Usage with both its sides, the external names, every status.eks field and the
// parameters with their defaults.
func renderTests() []metav1alpha1.CompositionTest {
	var cases []testCase
	cases = append(cases, identityCases()...)
	cases = append(cases, gatesCases()...)
	cases = append(cases, usagesCases()...)
	cases = append(cases, externalNamesCases()...)
	cases = append(cases, statusCases()...)
	cases = append(cases, paramsCases()...)
	return build(cases, 120)
}
