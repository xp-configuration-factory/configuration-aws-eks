"""
What the eks function renders, pinned from the outside: the identity of every
composed resource, each gate with the resources behind it observed, every Usage
with both its sides, the external names, every status.eks field and the
parameters with their defaults.

Two behaviours are not here: a render that fails (an unknown externalNames key,
a node count of 0 once the node group's gate is open) ends in a Fatal result,
which a CompositionTest cannot assert.
"""

import identity
import gates
import usages
import externalnames
import status
import params

items = identity.identityCases + gates.gatesCases + usages.usagesCases + externalnames.externalnamesCases + status.statusCases + params.paramsCases
