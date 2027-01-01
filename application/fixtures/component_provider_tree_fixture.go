/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package fixtures

import (
	"github.com/valkyrjaio/valkyrja-go/v26/application/contract"
)

// BranchComponentProviderFixture is a component provider of a second type, for
// a tree that holds a ComponentProviderFixture under it.
type BranchComponentProviderFixture struct {
	ComponentProviderFixture
}

// SelfCycleComponentProviderFixture is a component provider that names itself.
type SelfCycleComponentProviderFixture struct {
	ComponentProviderFixture
}

// GetComponentProviders returns a new provider of the same type.
func (p *SelfCycleComponentProviderFixture) GetComponentProviders(
	_ contract.ApplicationContract,
) []contract.ComponentProviderContract {
	return []contract.ComponentProviderContract{&SelfCycleComponentProviderFixture{}}
}

// CycleStartComponentProviderFixture is a component provider that names the
// provider that names it.
type CycleStartComponentProviderFixture struct {
	ComponentProviderFixture
}

// GetComponentProviders returns a new provider that names this type.
func (p *CycleStartComponentProviderFixture) GetComponentProviders(
	_ contract.ApplicationContract,
) []contract.ComponentProviderContract {
	return []contract.ComponentProviderContract{&CycleEndComponentProviderFixture{}}
}

// CycleEndComponentProviderFixture is the other provider of the cycle.
type CycleEndComponentProviderFixture struct {
	ComponentProviderFixture
}

// GetComponentProviders returns a new provider that names this type.
func (p *CycleEndComponentProviderFixture) GetComponentProviders(
	_ contract.ApplicationContract,
) []contract.ComponentProviderContract {
	return []contract.ComponentProviderContract{&CycleStartComponentProviderFixture{}}
}

// ValueComponentProviderFixture is a component provider that is no pointer, and
// that names itself.
type ValueComponentProviderFixture struct {
	*ComponentProviderFixture
}

// GetComponentProviders returns a new provider of the same type.
func (p ValueComponentProviderFixture) GetComponentProviders(
	_ contract.ApplicationContract,
) []contract.ComponentProviderContract {
	return []contract.ComponentProviderContract{ValueComponentProviderFixture{}}
}
