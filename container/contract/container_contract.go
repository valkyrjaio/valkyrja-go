/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

//nolint:interfacebloat // Parity with the PHP reference implementation.
type ContainerContract interface {
	ProvidersAwareContract

	// GetData returns the container's state.
	GetData() ContainerDataContract

	// SetFromData merges the state into the container.
	SetFromData(data ContainerDataContract)

	// Has reports whether the container resolves the binding key.
	Has(id string) bool

	// Bind records a factory for the binding key. The container calls the
	// factory for each resolution.
	Bind(id string, factory ServiceFactory) ContainerContract

	// BindAlias records an alias that points to a binding key.
	BindAlias(alias string, id string) ContainerContract

	// BindSingleton records a factory for the binding key. The container calls
	// the factory once and returns that instance for each later resolution.
	BindSingleton(id string, factory ServiceFactory) ContainerContract

	// SetSingleton records an instance for the binding key.
	SetSingleton(id string, singleton any) ContainerContract

	// IsAlias reports whether the binding key is an alias.
	IsAlias(id string) bool

	// IsService reports whether a factory is bound to the binding key.
	IsService(id string) bool

	// IsSingleton reports whether the binding key is a singleton binding or a
	// singleton instance.
	IsSingleton(id string) bool

	// IsSingletonBinding reports whether the binding key is bound as a
	// singleton.
	IsSingletonBinding(id string) bool

	// IsSingletonInstance reports whether an instance is set for the binding
	// key.
	IsSingletonInstance(id string) bool

	// Get resolves the binding key. It reports a failure where the container
	// resolves nothing.
	Get(id string, arguments []any) (any, error)

	// GetAliasedID returns the binding key that the alias points to, and
	// reports whether the container holds the alias.
	GetAliasedID(alias string) (string, bool)

	// GetAliased resolves the binding key as an alias. It reports a failure
	// where the key is no alias.
	GetAliased(id string, arguments []any) (any, error)

	// GetService resolves the binding key as a service. It reports a failure
	// where no factory is bound to the key.
	GetService(id string, arguments []any) (any, error)

	// GetSingleton resolves the binding key as a singleton. It reports a
	// failure where the key is no singleton.
	GetSingleton(id string) (any, error)
}
